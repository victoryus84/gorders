package payment

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/victoryus84/gorders/internal/config"
)

// MAIBClient definește contractul public folosit de PaymentService.
// Ascunde detaliile HTTP, gestionarea token-urilor și criptografia semnăturii.
type MAIBClient interface {
	CreateDirectPayment(req DirectPayRequest) (*DirectPayResult, error)
	VerifyCallbackSignature(rawResult json.RawMessage, receivedSignature string) bool
}

// maibClient păstrează configurația, clientul HTTP și cache-ul în memorie
// pentru token-urile de acces (protejate cu RWMutex pentru cereri concurente).
type maibClient struct {
	cfg        *config.Config
	httpClient *http.Client

	mu               sync.RWMutex
	accessToken      string
	accessExpiresAt  time.Time
	refreshToken     string
	refreshExpiresAt time.Time
}

// NewMAIBClient este constructorul apelat de Uber Fx la pornirea aplicației.
// Ce face:
// 1. Setează adresa de bază oficială MAIB dacă nu a fost configurată în .env.
// 2. Inițializează un client HTTP cu timeout de 15 secunde (ca serverul să nu rămână blocat dacă MAIB răspunde greu).
func NewMAIBClient(cfg *config.Config) MAIBClient {
	baseURL := strings.TrimRight(cfg.MAIBBaseURL, "/")
	if baseURL == "" {
		cfg.MAIBBaseURL = "https://api.maibmerchants.md/v1"
	}
	return &maibClient{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// --- DTO-uri interne pentru comunicarea cu API-ul MAIB ---

type tokenResponse struct {
	Result struct {
		AccessToken      string `json:"accessToken"`
		ExpiresIn        int    `json:"expiresIn"`
		RefreshToken     string `json:"refreshToken"`
		RefreshExpiresIn int    `json:"refreshExpiresIn"`
		TokenType        string `json:"tokenType"`
	} `json:"result"`
	Ok     bool        `json:"ok"`
	Errors []maibError `json:"errors"`
}

type maibError struct {
	ErrorCode    string `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}

type DirectPayRequest struct {
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	ClientIP    string  `json:"clientIp"`
	Language    string  `json:"language"`
	Description string  `json:"description,omitempty"`
	ClientName  string  `json:"clientName,omitempty"`
	Email       string  `json:"email,omitempty"`
	Phone       string  `json:"phone,omitempty"`
	OrderID     string  `json:"orderId"`
	CallbackURL string  `json:"callbackUrl,omitempty"`
	OkURL       string  `json:"okUrl,omitempty"`
	FailURL     string  `json:"failUrl,omitempty"`
}

type DirectPayResult struct {
	PayID   string `json:"payId"`
	OrderID string `json:"orderId"`
	PayURL  string `json:"payUrl"`
}

type directPayResponse struct {
	Result DirectPayResult `json:"result"`
	Ok     bool            `json:"ok"`
	Errors []maibError     `json:"errors"`
}

// --- 1. GENERARE / REÎNNOIRE ACCESS TOKEN (/generate-token) ---

// getAccessToken returnează un Access Token valid pentru autorizarea cererilor către MAIB.
// Cum funcționează în interior:
// 1. Citește din memorie (RLock) și verifică dacă token-ul existent mai are cel puțin 30s până la expirare.
// 2. Dacă a expirat, blochează scrierea (Lock) ca două cereri simultane să nu ceară două token-uri în paralel.
// 3. Încearcă mai întâi reînnoirea rapidă folosind refreshToken (dacă acesta mai este valabil).
// 4. Dacă nici refreshToken nu mai e valid, cere un set nou de token-uri cu projectId și projectSecret.
func (c *maibClient) getAccessToken() (string, error) {
	c.mu.RLock()
	if c.accessToken != "" && time.Now().Add(30*time.Second).Before(c.accessExpiresAt) {
		token := c.accessToken
		c.mu.RUnlock()
		return token, nil
	}
	refresh := c.refreshToken
	refreshValid := refresh != "" && time.Now().Add(30*time.Second).Before(c.refreshExpiresAt)
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	// Verificare dublă: altă cerere concurentă ar fi putut reînnoi deja token-ul cât am așteptat Lock-ul
	if c.accessToken != "" && time.Now().Add(30*time.Second).Before(c.accessExpiresAt) {
		return c.accessToken, nil
	}

	// Încercăm mai întâi cu refreshToken dacă este încă valid
	if refreshValid {
		if tok, err := c.requestToken(map[string]string{"refreshToken": refresh}); err == nil {
			return tok, nil
		}
	}

	// Generare nouă cu projectId și projectSecret
	return c.requestToken(map[string]string{
		"projectId":     c.cfg.MAIBProjectID,
		"projectSecret": c.cfg.MAIBProjectSecret,
	})
}

// requestToken execută cererea HTTP POST efectivă către endpoint-ul /generate-token al MAIB.
// Ce face:
// 1. Transformă payload-ul (projectId+projectSecret SAU refreshToken) în JSON.
// 2. Trimite cererea și citește răspunsul JSON de la MAIB.
// 3. Dacă MAIB răspunde cu ok: false, returnează o eroare clară formatată cu formatMAIBErrors.
// 4. Salvează în memorie noul accessToken, refreshToken și momentele lor exacte de expirare.
func (c *maibClient) requestToken(payload map[string]string) (string, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(c.cfg.MAIBBaseURL, "/") + "/generate-token"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", errors.New("eroare rețea MAIB generate-token: " + err.Error())
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var parsed tokenResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", errors.New("răspuns JSON invalid de la MAIB token: " + err.Error())
	}

	if !parsed.Ok || parsed.Result.AccessToken == "" {
		return "", errors.New("MAIB token refuzat: " + formatMAIBErrors(parsed.Errors))
	}

	now := time.Now()
	c.accessToken = parsed.Result.AccessToken
	c.accessExpiresAt = now.Add(time.Duration(parsed.Result.ExpiresIn) * time.Second)
	c.refreshToken = parsed.Result.RefreshToken
	c.refreshExpiresAt = now.Add(time.Duration(parsed.Result.RefreshExpiresIn) * time.Second)

	return c.accessToken, nil
}

// --- 2. INIȚIERE PLATĂ DIRECTĂ (/pay) ---

// CreateDirectPayment creează o sesiune de plată la MAIB și întoarce link-ul de checkout (PayURL).
// Ce face:
// 1. Obține un token valid prin getAccessToken().
// 2. Completează URL-urile implicite din .env (CallbackURL, OkURL, FailURL) dacă nu au fost trimise manual.
// 3. Trimite datele tranzacției (sumă, valută, IP client, OrderID) la POST /pay cu header-ul Authorization: Bearer.
// 4. Returnează payId (ID-ul tranzacției în sistemul MAIB) și payUrl (pagina unde redirecționăm cumpărătorul).
func (c *maibClient) CreateDirectPayment(payReq DirectPayRequest) (*DirectPayResult, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	if payReq.CallbackURL == "" {
		payReq.CallbackURL = c.cfg.MAIBCallbackURL
	}
	if payReq.OkURL == "" {
		payReq.OkURL = c.cfg.MAIBOkURL
	}
	if payReq.FailURL == "" {
		payReq.FailURL = c.cfg.MAIBFailURL
	}
	if payReq.Language == "" {
		payReq.Language = "ro"
	}

	bodyBytes, err := json.Marshal(payReq)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(c.cfg.MAIBBaseURL, "/") + "/pay"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, errors.New("eroare rețea MAIB /pay: " + err.Error())
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsed directPayResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, errors.New("răspuns JSON invalid de la MAIB /pay: " + err.Error())
	}

	if !parsed.Ok || parsed.Result.PayURL == "" {
		return nil, errors.New("MAIB /pay a eșuat: " + formatMAIBErrors(parsed.Errors))
	}

	return &parsed.Result, nil
}

// --- 3. VERIFICARE SIGNATURE KEY LA WEBHOOK ---

// VerifyCallbackSignature verifică dacă notificarea primită la webhook vine autentic de la MAIB.
// Algoritmul impus de documentația MAIB e-Commerce v1:
// 1. Citește obiectul JSON "result" păstrând numerele exacte (UseNumber) ca să nu piardă zecimalele.
// 2. Extrage toate valorile sortate alfabetic după cheie prin flattenSortedValues.
// 3. Adaugă la final cheia secretă MAIBSignatureKey și le unește cu ":".
// 4. Calculează hash-ul SHA-256, îl encodează în Base64 și îl compară securizat (hmac.Equal) cu semnătura primită.
func (c *maibClient) VerifyCallbackSignature(rawResult json.RawMessage, receivedSignature string) bool {
	if len(rawResult) == 0 || strings.TrimSpace(receivedSignature) == "" || c.cfg.MAIBSignatureKey == "" {
		return false
	}

	dec := json.NewDecoder(bytes.NewReader(rawResult))
	dec.UseNumber()

	var data map[string]any
	if err := dec.Decode(&data); err != nil {
		return false
	}

	values := flattenSortedValues(data)
	values = append(values, c.cfg.MAIBSignatureKey)

	signString := strings.Join(values, ":")
	hash := sha256.Sum256([]byte(signString))
	expectedSignature := base64.StdEncoding.EncodeToString(hash[:])

	return hmac.Equal([]byte(expectedSignature), []byte(strings.TrimSpace(receivedSignature)))
}

// flattenSortedValues este o funcție ajutătoare recursivă pentru semnătura webhook-ului.
// Ce face:
// 1. Sortează alfabetic (fără a ține cont de majuscule/minuscule) toate cheile din obiectul JSON.
// 2. Sare peste valorile null sau șirurile goale "" (conform regulii MAIB).
// 3. Dacă întâlnește un câmp de sumă fără punct zecimal (ex: 100), îl formatează cu 2 zecimale ("100.00").
// 4. Dacă există obiecte imbricate (map[string]any), intră recursiv în ele și le extrage valorile în aceeași ordine.
func flattenSortedValues(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return strings.ToLower(keys[i]) < strings.ToLower(keys[j])
	})

	var out []string
	for _, k := range keys {
		val := m[k]
		if val == nil {
			continue
		}
		switch v := val.(type) {
		case string:
			if v != "" {
				out = append(out, v)
			}
		case json.Number:
			s := v.String()
			if isAmountField(k) && !strings.Contains(s, ".") {
				if f, err := strconv.ParseFloat(s, 64); err == nil {
					s = strconv.FormatFloat(f, 'f', 2, 64)
				}
			}
			out = append(out, s)
		case bool:
			out = append(out, strconv.FormatBool(v))
		case map[string]any:
			out = append(out, flattenSortedValues(v)...)
		}
	}
	return out
}

// isAmountField verifică dacă numele unui câmp JSON reprezintă o sumă financiară.
// MAIB cere ca aceste 3 câmpuri să aibă întotdeauna două zecimale (ex: "150.00") la calculul semnăturii.
func isAmountField(key string) bool {
	k := strings.ToLower(key)
	return k == "amount" || k == "confirmamount" || k == "refundamount"
}

// formatMAIBErrors transformă lista de erori JSON primită de la MAIB într-un singur string clar.
// Exemplu rezultat: "[1001] Invalid projectId; [1002] Unauthorized".
func formatMAIBErrors(errs []maibError) string {
	if len(errs) == 0 {
		return "eroare necunoscută"
	}
	parts := make([]string, 0, len(errs))
	for _, e := range errs {
		parts = append(parts, "["+e.ErrorCode+"] "+e.ErrorMessage)
	}
	return strings.Join(parts, "; ")
}