package service

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/victoryus84/gorders/internal/logger"
	"github.com/victoryus84/gorders/internal/models"
	"github.com/victoryus84/gorders/internal/payment"
	"github.com/victoryus84/gorders/internal/repository"
)

// MAIBCallbackPayload reprezintă structura brută (plicul JSON) trimisă de MAIB la webhook.
// Păstrăm "result" ca json.RawMessage (bytes neparsați) ca să putem verifica semnătura
// exact pe textul original trimis de bancă, fără ca Go să reordoneze câmpurile.
type MAIBCallbackPayload struct {
	Result    json.RawMessage `json:"result"`
	Signature string          `json:"signature"`
}

// MAIBCallbackResult reprezintă datele efective ale tranzacției din interiorul câmpului "result"
// (extras abia DUPĂ ce semnătura a fost validată cu succes).
type MAIBCallbackResult struct {
	PayID         string  `json:"payId"`
	OrderID       string  `json:"orderId"`
	Status        string  `json:"status"`
	StatusCode    string  `json:"statusCode"`
	StatusMessage string  `json:"statusMessage"`
	ThreeDS       string  `json:"threeDs"`
	RRN           string  `json:"rrn"`
	Approval      string  `json:"approval"`
	CardNumber    string  `json:"cardNumber"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
}

// PaymentService definește contractul public folosit de PaymentHandler.
type PaymentService interface {
	InitiateVoucherPayment(voucherToken, clientIP string) (payURL string, payID string, err error)
	HandleMAIBWebhook(rawBody []byte) error
}

// paymentService leagă între ele cele 3 unelte necesare procesării plăților:
// - paymentRepo: salvează și actualizează istoricul tranzacțiilor în tabela "payments"
// - voucherRepo: citește voucherul și îl activează după confirmarea plății
// - maibClient: comunică prin HTTP cu API-ul MAIB și verifică semnăturile
type paymentService struct {
	paymentRepo repository.PaymentRepository
	voucherRepo repository.VoucherRepository
	maibClient  payment.MAIBClient
}

// NewPaymentService este constructorul apelat automat de Uber Fx la pornirea serverului.
// Primește repozitoarele și clientul MAIB injectate de Fx și returnează interfața PaymentService.
func NewPaymentService(
	paymentRepo repository.PaymentRepository,
	voucherRepo repository.VoucherRepository,
	maibClient payment.MAIBClient,
) PaymentService {
	return &paymentService{
		paymentRepo: paymentRepo,
		voucherRepo: voucherRepo,
		maibClient:  maibClient,
	}
}

// InitiateVoucherPayment pornește o sesiune de plată cu cardul pentru un voucher creat anterior.
// Ce face pas cu pas în interior:
// 1. Caută voucherul în baza de date după token-ul lui unic (voucherToken).
// 2. Verifică dacă voucherul este în starea "pending_payment" (ca să nu poată fi plătit de două ori).
// 3. Pregătește codul valutei (implicit "MDL" dacă nu este setat altceva pe voucher).
// 4. Trimite cererea către MAIB (/pay) prin maibClient, trimițând voucher.Token pe post de OrderID.
// 5. Creează o înregistrare în tabela "payments" cu status "pending" și salvează PayID + PayURL.
// 6. Returnează link-ul de plată (PayURL) către handler, ca frontend-ul să redirecționeze clientul la bancă.
func (svc *paymentService) InitiateVoucherPayment(voucherToken, clientIP string) (string, string, error) {
	voucher, err := svc.voucherRepo.FindVoucherByToken(voucherToken)
	if err != nil {
		return "", "", err
	}
	if voucher.Status != "pending_payment" {
		return "", "", errors.New("voucherul nu așteaptă plată")
	}

	currencyCode := "MDL"
	if voucher.Currency.Code != "" {
		currencyCode = voucher.Currency.Code
	}

	res, err := svc.maibClient.CreateDirectPayment(payment.DirectPayRequest{
		Amount:      voucher.InitialAmount,
		Currency:    currencyCode,
		ClientIP:    clientIP,
		Language:    voucher.Language,
		Description: "Voucher cadou " + voucher.Code,
		ClientName:  voucher.BuyerName,
		Email:       voucher.BuyerEmail,
		Phone:       voucher.BuyerPhone,
		OrderID:     voucher.Token,
	})
	if err != nil {
		return "", "", err
	}

	payRecord := &models.Payment{
		Provider:       "maib",
		PayID:          res.PayID,
		OrderReference: voucher.Token,
		VoucherID:      &voucher.ID,
		Amount:         voucher.InitialAmount,
		CurrencyID:     voucher.CurrencyID,
		Status:         "pending",
		PayURL:         res.PayURL,
	}
	if err := svc.paymentRepo.Create(payRecord); err != nil {
		return "", "", err
	}

	return res.PayURL, res.PayID, nil
}

// HandleMAIBWebhook procesează notificarea asincronă trimisă de serverele MAIB după finalizarea plății.
// Ce face pas cu pas în interior:
// 1. Parsează plicul JSON (result + signature).
// 2. Verifică OBLIGATORIU semnătura criptografică cu MAIBSignatureKey (oprește imediat orice cerere falsificată).
// 3. Extrage detaliile tranzacției (PayID, Status, RRN, CardNumber) din obiectul "result".
// 4. Caută tranzacția în tabela "payments" după PayID.
// 5. Idempotență: dacă plata are deja status "ok" (MAIB uneori retrimite același webhook de 2-3 ori),
//    se oprește imediat fără eroare ca să nu activeze voucherul sau să scrie audit log-ul de două ori.
// 6. Salvează detaliile tehnice primite de la bancă (StatusCode, RRN, card mascat, RawCallback).
// 7. Dacă Status == "OK": marchează plata ca "ok" cu data curentă (PaidAt), activează voucherul asociat
//    și înregistrează evenimentul în jurnalul de audit (VoucherAuditLog).
// 8. Dacă Status != "OK" (ex: "FAILED", "DECLINED"): salvează statusul eșuat în tabela "payments".
func (svc *paymentService) HandleMAIBWebhook(rawBody []byte) error {
	var envelope MAIBCallbackPayload
	if err := json.Unmarshal(rawBody, &envelope); err != nil {
		return errors.New("JSON callback invalid: " + err.Error())
	}

	// 1. Verificare obligatorie Signature Key
	if !svc.maibClient.VerifyCallbackSignature(envelope.Result, envelope.Signature) {
		return errors.New("semnătură MAIB invalidă")
	}

	var result MAIBCallbackResult
	if err := json.Unmarshal(envelope.Result, &result); err != nil {
		return errors.New("obiect result invalid: " + err.Error())
	}

	payRecord, err := svc.paymentRepo.FindByPayID(result.PayID)
	if err != nil {
		return errors.New("tranzacție inexistentă pentru payId=" + result.PayID + ": " + err.Error())
	}

	// 2. Idempotență: dacă plata a fost deja confirmată cu OK, răspundem 200 fără dublare
	if payRecord.Status == "ok" {
		return nil
	}

	payRecord.StatusCode = result.StatusCode
	payRecord.StatusMessage = result.StatusMessage
	payRecord.RRN = result.RRN
	payRecord.ApprovalCode = result.Approval
	payRecord.CardNumber = result.CardNumber
	payRecord.ThreeDS = result.ThreeDS
	payRecord.RawCallback = string(rawBody)

	if strings.EqualFold(result.Status, "OK") {
		now := time.Now()
		payRecord.Status = "ok"
		payRecord.PaidAt = &now
		if err := svc.paymentRepo.Update(payRecord); err != nil {
			return err
		}

		// 3. Activăm voucherul asociat (OrderReference == Voucher.Token)
		voucher, err := svc.voucherRepo.ActivateVoucherAfterPayment(payRecord.OrderReference, result.PayID)
		if err != nil {
			logger.LogError("Eroare la activarea voucherului după confirmarea MAIB", err)
			return err
		}

		_ = svc.voucherRepo.CreateAuditLog(&models.VoucherAuditLog{
			VoucherID: &voucher.ID,
			ActorType: "system",
			Action:    "voucher_activated_maib",
			Details:   "Plată MAIB confirmată (payId: " + result.PayID + ", RRN: " + result.RRN + ", card: " + result.CardNumber + ")",
		})
		return nil
	}

	payRecord.Status = strings.ToLower(result.Status)
	return svc.paymentRepo.Update(payRecord)
}