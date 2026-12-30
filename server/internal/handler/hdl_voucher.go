package handler

import (
	"strings"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/victoryus84/gorders/internal/dto"
	"github.com/victoryus84/gorders/internal/logger"
	"github.com/victoryus84/gorders/internal/middleware"
	"github.com/victoryus84/gorders/internal/repository"
	"github.com/victoryus84/gorders/internal/service"
)

type VoucherHandler struct {
	svc service.VoucherService
}

func NewVoucherHandler(svc service.VoucherService) *VoucherHandler {
	return &VoucherHandler{svc: svc}
}

// RegisterVoucherRoutes - apelat automat de Uber Fx prin fx.Invoke în handler/module.go
func RegisterVoucherRoutes(r *gin.Engine, h *VoucherHandler) {
	// 1. Rute Publice (Magazin Web + Pagina Destinatarului /gift/:token)
	pub := r.Group("/api/v1/public/vouchers")
	{
		pub.POST("/checkout", h.Checkout)
		pub.POST("/webhook/payment", h.PaymentWebhook)
		pub.GET("/:token", h.GetByToken)
		pub.POST("/:token/confirm-spend", h.ConfirmSpend)
	}

	// 2. Rute POS Partener (Protejate JWT)
	pos := r.Group("/api/v1/pos/vouchers")
	pos.Use(middleware.AuthJWT())
	{
		pos.GET("/lookup", h.PartnerLookup)
		pos.POST("/spend", h.InitiateSpend)
		pos.POST("/transactions/:uuid/cancel", h.CancelTransaction)
		pos.GET("/transactions", h.GetPartnerTransactions)
	}

	// 3. Rute Admin (Decontări Parteneri)
	admin := r.Group("/api/v1/admin/vouchers")
	admin.Use(middleware.AuthJWT())
	{
		admin.POST("/transactions/:id/mark-paid", h.MarkPayoutPaid)
	}
}

// --- HANDLERE PUBLICE ---

func (h *VoucherHandler) Checkout(c *gin.Context) {
	var req dto.CheckoutVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date invalide: " + err.Error()})
		return
	}

	voucherResp, linkPassword, err := h.svc.CheckoutVoucher(req, c.ClientIP())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"voucher":       voucherResp,
		"link_password": linkPassword, // returnat doar la creare dacă protecția cu parolă este activă
	})
}

// PaymentWebhook - confirmă plata de la bancă (sau butonul de simulare din frontend în dev)
func (h *VoucherHandler) PaymentWebhook(c *gin.Context) {
	var payload struct {
		Token      string `json:"token" binding:"required"`
		PaymentRef string `json:"payment_ref"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload invalid"})
		return
	}

	voucher, err := h.svc.ConfirmPaymentWebhook(payload.Token, payload.PaymentRef)
	if err != nil {
		logger.LogError("Eroare la activarea voucherului după plată", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "active",
		"token":  voucher.Token,
	})
}

func (h *VoucherHandler) GetByToken(c *gin.Context) {
	token := c.Param("token")
	resp, err := h.svc.GetVoucherByToken(token)
	if err != nil {
		if errors.Is(err, repository.ErrVoucherNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *VoucherHandler) ConfirmSpend(c *gin.Context) {
	var req dto.ConfirmSpendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date invalide: " + err.Error()})
		return
	}

	tx, err := h.svc.ConfirmSpend(req, c.ClientIP())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":            "completed",
		"amount_spent":      tx.Amount,
		"remaining_balance": tx.BalanceAfter,
	})
}

// --- HANDLERE POS PARTENER ---

func (h *VoucherHandler) PartnerLookup(c *gin.Context) {
	if extractUintFromContext(c, "client_id") == 0 && c.GetString("role") != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Contul nu este asociat unui partener activ"})
		return
	}

	code := strings.TrimSpace(c.Query("code"))
	pin := strings.TrimSpace(c.Query("pin"))
	if code == "" && pin == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Furnizați codul QR sau PIN-ul voucherului"})
		return
	}

	resp, err := h.svc.LookupVoucherForPartner(code, pin)
	if err != nil {
		if errors.Is(err, repository.ErrVoucherNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Protecție suplimentară până când câmpurile sunt eliminate/mascate în LookupVoucherForPartner
	resp.Token = ""
	resp.PinCode = ""

	c.JSON(http.StatusOK, resp)
}

func (h *VoucherHandler) InitiateSpend(c *gin.Context) {
	var req dto.InitiateSpendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date invalide: " + err.Error()})
		return
	}

	partnerClientID := resolvePartnerClientID(c)
	if partnerClientID == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Contul nu este asociat unui partener activ"})
		return
	}

	var cashierID *uint
	if uid := extractUintFromContext(c, "user_id"); uid != 0 {
		cashierID = &uid
	}

	tx, smsCode, err := h.svc.InitiateSpend(partnerClientID, cashierID, req, c.ClientIP())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"transaction_uuid":    tx.UUID,
		"status":              tx.Status,
		"confirmation_method": tx.ConfirmationMethod,
		"confirm_expires_at":  tx.ConfirmExpiresAt,
		"dev_sms_code":        smsCode, // va fi trimis prin SMS gateway în producție
	})
}

func (h *VoucherHandler) CancelTransaction(c *gin.Context) {
	partnerClientID := resolvePartnerClientID(c)
	if partnerClientID == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Contul nu este asociat unui partener activ"})
		return
	}

	txUUID := c.Param("uuid")

	var cashierID *uint
	if uid := extractUintFromContext(c, "user_id"); uid != 0 {
		cashierID = &uid
	}

	tx, err := h.svc.CancelTransaction(txUUID, partnerClientID, cashierID, c.ClientIP())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":          tx.Status,
		"refunded_amount": tx.Amount,
	})
}

func (h *VoucherHandler) GetPartnerTransactions(c *gin.Context) {
	partnerClientID := resolvePartnerClientID(c)
	if partnerClientID == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Contul nu este asociat unui partener activ"})
		return
	}

	payoutStatus := c.Query("payout_status") // "", "unpaid", "paid", "disputed"

	list, err := h.svc.GetPartnerTransactions(partnerClientID, payoutStatus)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// --- HANDLERE ADMIN ---

func (h *VoucherHandler) MarkPayoutPaid(c *gin.Context) {
	if c.GetString("role") != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Acces permis doar administratorilor"})
		return
	}

	txID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || txID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tranzacție invalid"})
		return
	}

	var req dto.MarkPayoutPaidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date invalide: " + err.Error()})
		return
	}

	uid := extractUintFromContext(c, "user_id")
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Identitate administrator lipsă în token"})
		return
	}
	adminID := &uid

	if err := h.svc.MarkPayoutPaid(uint(txID), req, adminID, c.ClientIP()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "paid"})
}

func extractUintFromContext(c *gin.Context, key string) uint {
	val, exists := c.Get(key)
	if !exists {
		return 0
	}
	switch v := val.(type) {
	case uint:
		return v
	case float64:
		return uint(v)
	case int:
		return uint(v)
	default:
		return 0
	}
}

func resolvePartnerClientID(c *gin.Context) uint {
	partnerClientID := extractUintFromContext(c, "client_id")
	if partnerClientID == 0 && c.GetString("role") == "admin" {
		if qID, err := strconv.ParseUint(c.Query("partner_client_id"), 10, 32); err == nil && qID > 0 {
			partnerClientID = uint(qID)
		}
	}
	return partnerClientID
}
