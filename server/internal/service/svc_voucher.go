package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/victoryus84/gorders/internal/dto"
	"github.com/victoryus84/gorders/internal/logger"
	"github.com/victoryus84/gorders/internal/models"
	"github.com/victoryus84/gorders/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// 1. INTERFAȚA PUBLICĂ
type VoucherService interface {
	// Flux Cumpărător & Destinatar (Public)
	CheckoutVoucher(req dto.CheckoutVoucherRequest, clientIP string) (*dto.VoucherPublicResponse, string, error)
	ConfirmPaymentWebhook(token, paymentRef string) (*models.Voucher, error)
	GetVoucherByToken(token string) (*dto.VoucherPublicResponse, error)
	ConfirmSpend(req dto.ConfirmSpendRequest, clientIP string) (*models.VoucherTransaction, error)

	// Flux Partener / POS (Protejat JWT)
	LookupVoucherForPartner(code, pin string) (*dto.VoucherPublicResponse, error)
	InitiateSpend(partnerClientID uint, cashierUserID *uint, req dto.InitiateSpendRequest, clientIP string) (*models.VoucherTransaction, string, error)
	CancelTransaction(txUUID string, partnerClientID uint, cashierUserID *uint, clientIP string) (*models.VoucherTransaction, error)
	GetPartnerTransactions(partnerClientID uint, payoutStatus string) ([]dto.VoucherTransactionSummary, error)

	// Flux Admin (Decontări)
	MarkPayoutPaid(txID uint, req dto.MarkPayoutPaidRequest, adminID *uint, clientIP string) error
}

// 2. STRUCTURA PRIVATĂ
type voucherService struct {
	voucherRepo  repository.VoucherRepository
	currencyRepo repository.CurrencyRepository
}

// 3. CONSTRUCTORUL UBER FX
func NewVoucherService(
	voucherRepo repository.VoucherRepository,
	currencyRepo repository.CurrencyRepository,
) VoucherService {
	return &voucherService{
		voucherRepo:  voucherRepo,
		currencyRepo: currencyRepo,
	}
}

// 4. IMPLEMENTĂRI

func (svc *voucherService) CheckoutVoucher(req dto.CheckoutVoucherRequest, clientIP string) (*dto.VoucherPublicResponse, string, error) {
	settings, err := svc.voucherRepo.GetSettings()
	if err != nil {
		return nil, "", fmt.Errorf("eroare la citirea setărilor de vouchere: %w", err)
	}

	// Validare limite 200 .. 10.000 MDL și rotunjire la 00 (pas 100)
	if req.Amount < settings.MinAmount || req.Amount > settings.MaxAmount {
		return nil, "", fmt.Errorf("suma trebuie să fie între %.0f și %.0f MDL", settings.MinAmount, settings.MaxAmount)
	}
	if !isMultipleOfStep(req.Amount, settings.AmountStep) {
		return nil, "", fmt.Errorf("suma trebuie să fie multiplu de %.0f (să se termine în 00)", settings.AmountStep)
	}

	// Rezolvare valută (implicit MDL)
	currencyCode := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if currencyCode == "" {
		currencyCode = "MDL"
	}
	currencyMap, err := svc.currencyRepo.GetCurrencyCodeMap()
	if err != nil {
		logger.LogError("Eroare la încărcarea valutelor pentru voucher", err)
		return nil, "", errors.New("nu s-au putut verifica valutele")
	}
	currencyID, ok := currencyMap[currencyCode]
	if !ok || currencyID == 0 {
		currencyID = 1 // Fallback MDL
	}

	// Rezolvare temă opțională
	var themeID *uint
	resolvedThemeCode := ""
	if code := strings.TrimSpace(req.ThemeCode); code != "" {
		if themeMap, err := svc.voucherRepo.GetThemeIDMap(); err == nil {
			if id, exists := themeMap[code]; exists && id != 0 {
				themeID = &id
				resolvedThemeCode = code
			}
		}
	}

	token, err := generateRandomHex(24)
	if err != nil {
		return nil, "", err
	}
	code, err := generateVoucherCode()
	if err != nil {
		return nil, "", err
	}
	pin, err := generateNumericCode(6)
	if err != nil {
		return nil, "", err
	}

	// Parolă opțională de 4 cifre pentru protecția linkului
	var linkPassPlain, linkPassHash string
	hasLinkPass := req.ProtectWithPin || settings.RequireLinkPassword
	if hasLinkPass {
		linkPassPlain, _ = generateNumericCode(4)
		hashed, err := bcrypt.GenerateFromPassword([]byte(linkPassPlain), bcrypt.DefaultCost)
		if err == nil {
			linkPassHash = string(hashed)
		}
	}

	lang := strings.ToLower(strings.TrimSpace(req.Language))
	switch lang {
	case "ro", "ru", "en":
	default:
		lang = "ro"
	}

	voucher := &models.Voucher{
		Token:            token,
		Code:             code,
		PinCode:          pin,
		LinkPasswordHash: linkPassHash,
		HasLinkPassword:  hasLinkPass,
		InitialAmount:    req.Amount,
		RemainingBalance: req.Amount,
		CurrencyID:       currencyID,
		ThemeID:          themeID,
		BuyerName:        strings.TrimSpace(req.BuyerName),
		BuyerEmail:       strings.TrimSpace(req.BuyerEmail),
		BuyerPhone:       strings.TrimSpace(req.BuyerPhone),
		RecipientName:    strings.TrimSpace(req.RecipientName),
		RecipientPhone:   strings.TrimSpace(req.RecipientPhone),
		GreetingMessage:  strings.TrimSpace(req.GreetingMessage),
		Language:         lang,
		Status:           "pending_payment",
		ExpiresAt:        time.Now().AddDate(0, 0, settings.DefaultValidityDays),
	}

	if err := svc.voucherRepo.CreateVoucher(voucher); err != nil {
		return nil, "", err
	}

	_ = svc.voucherRepo.CreateAuditLog(&models.VoucherAuditLog{
		VoucherID: &voucher.ID,
		ActorType: "buyer",
		Action:    "voucher_created",
		Details:   fmt.Sprintf("Nominal: %.2f %s, Cumpărător: %s", req.Amount, currencyCode, voucher.BuyerEmail),
		IPAddress: clientIP,
	})

	voucher.Currency = models.Currency{Code: currencyCode}
	if resolvedThemeCode != "" {
		voucher.Theme = &models.VoucherTheme{Code: resolvedThemeCode}
	}
	resp := svc.mapVoucherToPublicResponse(voucher, settings, nil)
	return resp, linkPassPlain, nil
}

func (svc *voucherService) ConfirmPaymentWebhook(token, paymentRef string) (*models.Voucher, error) {
	voucher, err := svc.voucherRepo.ActivateVoucherAfterPayment(token, paymentRef)
	if err != nil {
		return nil, err
	}

	_ = svc.voucherRepo.CreateAuditLog(&models.VoucherAuditLog{
		VoucherID: &voucher.ID,
		ActorType: "system",
		Action:    "voucher_activated",
		Details:   fmt.Sprintf("Plată confirmată (ref: %s)", paymentRef),
	})

	return voucher, nil
}

func (svc *voucherService) GetVoucherByToken(token string) (*dto.VoucherPublicResponse, error) {
	settings, err := svc.voucherRepo.GetSettings()
	if err != nil {
		return nil, err
	}

	voucher, err := svc.voucherRepo.FindVoucherByToken(token)
	if err != nil {
		return nil, err
	}

	// Expirare automată dacă a depășit data limită
	if (voucher.Status == "active" || voucher.Status == "partially_used") && time.Now().After(voucher.ExpiresAt) {
		_ = svc.voucherRepo.UpdateVoucherStatus(voucher.ID, "expired")
		voucher.Status = "expired"
	}

	pendingTx, _ := svc.voucherRepo.FindPendingTransactionByToken(token)
	return svc.mapVoucherToPublicResponse(voucher, settings, pendingTx), nil
}

func (svc *voucherService) LookupVoucherForPartner(code, pin string) (*dto.VoucherPublicResponse, error) {
	code = strings.TrimSpace(code)
	pin = strings.TrimSpace(pin)
	if code == "" && pin == "" {
		return nil, errors.New("furnizați codul QR sau PIN-ul voucherului")
	}

	settings, err := svc.voucherRepo.GetSettings()
	if err != nil {
		return nil, err
	}

	voucher, err := svc.voucherRepo.FindVoucherByCodeOrPin(code, pin)
	if err != nil {
		return nil, err
	}

	// Expirare automată dacă a depășit data limită (identic cu GetVoucherByToken)
	if (voucher.Status == "active" || voucher.Status == "partially_used") && time.Now().After(voucher.ExpiresAt) {
		_ = svc.voucherRepo.UpdateVoucherStatus(voucher.ID, "expired")
		voucher.Status = "expired"
	}

	resp := svc.mapVoucherToPublicResponse(voucher, settings, nil)
	// Partenerul (POS) nu trebuie să primească token-ul privat al linkului sau PIN-ul
	resp.Token = ""
	resp.PinCode = ""

	return resp, nil
}

func (svc *voucherService) InitiateSpend(
	partnerClientID uint,
	cashierUserID *uint,
	req dto.InitiateSpendRequest,
	clientIP string,
) (*models.VoucherTransaction, string, error) {
	settings, err := svc.voucherRepo.GetSettings()
	if err != nil {
		return nil, "", err
	}

	voucher, err := svc.voucherRepo.FindVoucherByCodeOrPin(strings.TrimSpace(req.Code), strings.TrimSpace(req.PinCode))
	if err != nil {
		return nil, "", err
	}

	if (voucher.Status != "active" && voucher.Status != "partially_used") || time.Now().After(voucher.ExpiresAt) {
		return nil, "", repository.ErrVoucherNotActive
	}

	// Validare reguli de sumă și fracționare
	if err := validateSpendAmount(voucher, req.Amount, settings); err != nil {
		return nil, "", err
	}

	method := strings.ToLower(strings.TrimSpace(req.ConfirmationMethod))
	if method != "sms_code" {
		method = "web_link"
	}

	var smsPlain, smsHash string
	if method == "sms_code" {
		if strings.TrimSpace(voucher.RecipientPhone) == "" {
			return nil, "", errors.New("voucherul nu are număr de telefon al destinatarului pentru confirmare SMS")
		}
		smsPlain, _ = generateNumericCode(4)
		if hashed, err := bcrypt.GenerateFromPassword([]byte(smsPlain), bcrypt.DefaultCost); err == nil {
			smsHash = string(hashed)
		}
	}

	vtx := &models.VoucherTransaction{
		VoucherID:          voucher.ID,
		ClientID:           partnerClientID,
		ClientAddressID:    req.ClientAddressID,
		CashierUserID:      cashierUserID,
		Amount:             req.Amount,
		BalanceBefore:      voucher.RemainingBalance,
		BalanceAfter:       voucher.RemainingBalance - req.Amount,
		ConfirmationMethod: method,
		SmsCodeHash:        smsHash,
		Status:             "pending_confirmation",
		ConfirmExpiresAt:   time.Now().Add(time.Duration(settings.ConfirmTimeoutMinutes) * time.Minute),
		PayoutStatus:       "unpaid",
	}

	if err := svc.voucherRepo.CreatePendingTransaction(vtx); err != nil {
		return nil, "", err
	}

	_ = svc.voucherRepo.CreateAuditLog(&models.VoucherAuditLog{
		VoucherID:     &voucher.ID,
		TransactionID: &vtx.ID,
		ClientID:      &partnerClientID,
		ActorType:     "partner",
		ActorID:       cashierUserID,
		Action:        "spend_initiated",
		Details:       fmt.Sprintf("Sumă solicitată: %.2f MDL (metodă: %s)", req.Amount, method),
		IPAddress:     clientIP,
	})

	return vtx, smsPlain, nil
}

func (svc *voucherService) ConfirmSpend(req dto.ConfirmSpendRequest, clientIP string) (*models.VoucherTransaction, error) {
	vtx, err := svc.voucherRepo.ConfirmTransactionAtomic(req.TransactionUUID)
	if err != nil {
		return nil, err
	}

	_ = svc.voucherRepo.CreateAuditLog(&models.VoucherAuditLog{
		VoucherID:     &vtx.VoucherID,
		TransactionID: &vtx.ID,
		ClientID:      &vtx.ClientID,
		ActorType:     "recipient",
		Action:        "spend_confirmed",
		Details:       fmt.Sprintf("Retragere confirmată: %.2f MDL, sold nou: %.2f MDL", vtx.Amount, vtx.BalanceAfter),
		IPAddress:     clientIP,
	})

	return vtx, nil
}

func (svc *voucherService) CancelTransaction(txUUID string, partnerClientID uint, cashierUserID *uint, clientIP string) (*models.VoucherTransaction, error) {
	vtx, err := svc.voucherRepo.CancelTransactionAtomic(txUUID, partnerClientID)
	if err != nil {
		return nil, err
	}

	_ = svc.voucherRepo.CreateAuditLog(&models.VoucherAuditLog{
		VoucherID:     &vtx.VoucherID,
		TransactionID: &vtx.ID,
		ClientID:      &partnerClientID,
		ActorType:     "partner",
		ActorID:       cashierUserID,
		Action:        "spend_cancelled",
		Details:       fmt.Sprintf("Anulare în fereastra de 5 minute pentru suma %.2f MDL", vtx.Amount),
		IPAddress:     clientIP,
	})

	return vtx, nil
}

func (svc *voucherService) GetPartnerTransactions(partnerClientID uint, payoutStatus string) ([]dto.VoucherTransactionSummary, error) {
	txs, err := svc.voucherRepo.GetTransactionsByPartner(partnerClientID, payoutStatus)
	if err != nil {
		return nil, err
	}

	res := make([]dto.VoucherTransactionSummary, 0, len(txs))
	for _, t := range txs {
		res = append(res, dto.VoucherTransactionSummary{
			UUID:               t.UUID,
			Amount:             t.Amount,
			BalanceAfter:       t.BalanceAfter,
			ConfirmationMethod: t.ConfirmationMethod,
			Status:             t.Status,
			PayoutStatus:       t.PayoutStatus,
			ConfirmExpiresAt:   t.ConfirmExpiresAt,
			ConfirmedAt:        t.ConfirmedAt,
			CancellableUntil:   t.CancellableUntil,
		})
	}
	return res, nil
}

func (svc *voucherService) MarkPayoutPaid(txID uint, req dto.MarkPayoutPaidRequest, adminID *uint, clientIP string) error {
	if err := svc.voucherRepo.UpdatePayoutStatus(txID, "paid", &req.BankAccountID, req.PayoutReceiptURL, adminID); err != nil {
		return err
	}

	_ = svc.voucherRepo.CreateAuditLog(&models.VoucherAuditLog{
		TransactionID: &txID,
		ActorType:     "admin",
		ActorID:       adminID,
		Action:        "payout_marked_paid",
		Details:       fmt.Sprintf("Transfer efectuat în contul IBAN #%d, chitanță: %s", req.BankAccountID, req.PayoutReceiptURL),
		IPAddress:     clientIP,
	})
	return nil
}

// --- HELPERE PRIVATE DE VALIDARE ȘI GENERARE ---

func validateSpendAmount(v *models.Voucher, amount float64, s *models.VoucherSettings) error {
	if amount <= 0 || amount > v.RemainingBalance {
		return fmt.Errorf("suma trebuie să fie pozitivă și cel mult soldul disponibil (%.0f MDL)", v.RemainingBalance)
	}
	if !isMultipleOfStep(amount, s.AmountStep) {
		return fmt.Errorf("suma retrasă trebuie să fie multiplu de %.0f MDL", s.AmountStep)
	}

	// Sub 2000 MDL voucherul NU se fracționează — se folosește integral
	if v.InitialAmount < s.SplitMinVoucherAmount {
		if math.Abs(amount-v.RemainingBalance) > 0.001 {
			return fmt.Errorf("voucherele sub %.0f MDL nu pot fi fracționate; trebuie utilizată toată suma (%.0f MDL)", s.SplitMinVoucherAmount, v.RemainingBalance)
		}
		return nil
	}

	// De la 2000 MDL în sus: minim 1000 MDL per retragere (cu excepția cazului în care restul rămas este deja sub 1000 MDL)
	if v.RemainingBalance >= s.SplitMinSpendAmount && amount < s.SplitMinSpendAmount {
		return fmt.Errorf("suma minimă de retragere la fracționare este %.0f MDL", s.SplitMinSpendAmount)
	}
	if v.RemainingBalance < s.SplitMinSpendAmount && math.Abs(amount-v.RemainingBalance) > 0.001 {
		return fmt.Errorf("soldul rămas (%.0f MDL) este sub pragul de fracționare și trebuie utilizat integral", v.RemainingBalance)
	}

	return nil
}

func isMultipleOfStep(amount, step float64) bool {
	if step <= 0 {
		return true
	}
	rem := math.Mod(math.Round(amount*100), math.Round(step*100))
	return math.Abs(rem) < 0.001
}

func (svc *voucherService) mapVoucherToPublicResponse(
	v *models.Voucher,
	s *models.VoucherSettings,
	pendingTx *models.VoucherTransaction,
) *dto.VoucherPublicResponse {
	currencyCode := "MDL"
	if v.Currency.Code != "" {
		currencyCode = v.Currency.Code
	}

	canSplit := v.InitialAmount >= s.SplitMinVoucherAmount && v.RemainingBalance > s.SplitMinSpendAmount
	minSpend := v.RemainingBalance
	if canSplit {
		minSpend = s.SplitMinSpendAmount
	}

	history := make([]dto.VoucherTransactionSummary, 0, len(v.Transactions))
	for _, t := range v.Transactions {
		if t.Status == "pending_confirmation" {
			continue
		}
		history = append(history, dto.VoucherTransactionSummary{
			UUID:               t.UUID,
			PartnerName:        t.Client.Name,
			Amount:             t.Amount,
			BalanceAfter:       t.BalanceAfter,
			ConfirmationMethod: t.ConfirmationMethod,
			Status:             t.Status,
			PayoutStatus:       t.PayoutStatus,
			ConfirmExpiresAt:   t.ConfirmExpiresAt,
			ConfirmedAt:        t.ConfirmedAt,
			CancellableUntil:   t.CancellableUntil,
		})
	}

	var pendingSummary *dto.VoucherTransactionSummary
	if pendingTx != nil {
		pendingSummary = &dto.VoucherTransactionSummary{
			UUID:               pendingTx.UUID,
			PartnerName:        pendingTx.Client.Name,
			Amount:             pendingTx.Amount,
			BalanceAfter:       v.RemainingBalance - pendingTx.Amount,
			ConfirmationMethod: pendingTx.ConfirmationMethod,
			Status:             pendingTx.Status,
			ConfirmExpiresAt:   pendingTx.ConfirmExpiresAt,
		}
	}

	var themeCode, primaryColor, secondaryColor string
	if v.Theme != nil {
		themeCode = v.Theme.Code
		primaryColor = v.Theme.PrimaryColor
		secondaryColor = v.Theme.SecondaryColor
	}

	return &dto.VoucherPublicResponse{
		Token:            v.Token,
		Code:             v.Code,
		PinCode:          v.PinCode,
		InitialAmount:    v.InitialAmount,
		RemainingBalance: v.RemainingBalance,
		CurrencyCode:     currencyCode,
		RecipientName:    v.RecipientName,
		GreetingMessage:  v.GreetingMessage,
		Language:         v.Language,
		Status:           v.Status,
		ExpiresAt:        v.ExpiresAt,
		CanSplit:         canSplit,
		MinSpendAmount:   minSpend,
		PendingTx:        pendingSummary,
		History:          history,
		ThemeCode:        themeCode,
		PrimaryColor:     primaryColor,
		SecondaryColor:   secondaryColor,
	}
}

func generateRandomHex(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func generateVoucherCode() (string, error) {
	raw, err := generateRandomHex(4)
	if err != nil {
		return "", err
	}
	return "GV-" + strings.ToUpper(raw), nil
}

func generateNumericCode(digits int) (string, error) {
	var sb strings.Builder
	for i := 0; i < digits; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		sb.WriteString(n.String())
	}
	return sb.String(), nil
}
