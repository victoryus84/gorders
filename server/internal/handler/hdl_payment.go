package handler

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/victoryus84/gorders/internal/logger"
	"github.com/victoryus84/gorders/internal/service"
)

type PaymentHandler struct {
	svc service.PaymentService
}

func NewPaymentHandler(svc service.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

// RegisterPaymentRoutes - apelat automat de Uber Fx prin fx.Invoke în handler/module.go
func RegisterPaymentRoutes(r *gin.Engine, h *PaymentHandler) {
	pub := r.Group("/api/v1/public/payments/maib")
	{
		pub.POST("/initiate", h.InitiateVoucherPayment)
		pub.POST("/webhook", h.MAIBWebhook)
	}
}

func (h *PaymentHandler) InitiateVoucherPayment(c *gin.Context) {
	var req struct {
		VoucherToken string `json:"voucher_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "voucher_token este obligatoriu"})
		return
	}

	payURL, payID, err := h.svc.InitiateVoucherPayment(req.VoucherToken, c.ClientIP())
	if err != nil {
		logger.LogError("Eroare la inițierea plății MAIB", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pay_id":  payID,
		"pay_url": payURL,
	})
}

// MAIBWebhook - primește notificarea asincronă de la serverele MAIB
// Răspunde cu 200 OK DOAR dacă semnătura este validă; altfel 400 ca MAIB să retrimită
func (h *PaymentHandler) MAIBWebhook(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil || len(rawBody) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body gol"})
		return
	}

	if err := h.svc.HandleMAIBWebhook(rawBody); err != nil {
		logger.LogError("Webhook MAIB respins", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}