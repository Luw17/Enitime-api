package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"enitime-api/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

func TestIsValidOrderStatus(t *testing.T) {
	for _, valid := range []string{"pendente", "enviado", "concluido", "cancelado"} {
		if !isValidOrderStatus(valid) {
			t.Errorf("isValidOrderStatus(%q) = false, want true", valid)
		}
	}
	for _, invalid := range []string{"", "atendido", "em_andamento", "PENDENTE", "entregue"} {
		if isValidOrderStatus(invalid) {
			t.Errorf("isValidOrderStatus(%q) = true, want false", invalid)
		}
	}
}

func TestBuildOrderStatusUpdateMessage(t *testing.T) {
	order := map[string]any{
		"id":             int64(42),
		"descricao_peca": "Tela - iPhone 11",
		"quantidade":     int64(2),
	}

	message := buildOrderStatusUpdateMessage(order, "pendente", "enviado", "Loja Alpha")
	for _, want := range []string{
		"📦 <b>Atualização no seu pedido #42</b>",
		"🏪 <b>Loja:</b> Loja Alpha",
		"🔧 <b>Peça:</b> 2x Tela - iPhone 11",
		"🔄 <b>Status:</b> ⏳ Pendente → 🚚 Enviado",
		"Sua peça foi enviada para entrega!",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("mensagem sem %q:\n%s", want, message)
		}
	}
	if strings.HasSuffix(message, "\n") {
		t.Errorf("mensagem termina com quebra de linha: %q", message)
	}
}

func TestBuildOrderStatusUpdateMessageEscapesHTML(t *testing.T) {
	order := map[string]any{
		"id":             int64(7),
		"descricao_peca": "Tela <i>OLED</i> & LCD",
		"quantidade":     int64(1),
	}
	message := buildOrderStatusUpdateMessage(order, "enviado", "cancelado", `<b>Loja & "Cia"</b>`)
	for _, forbidden := range []string{"<i>OLED", "<b>Loja &"} {
		if strings.Contains(message, forbidden) {
			t.Errorf("mensagem contém HTML não escapado %q:\n%s", forbidden, message)
		}
	}
	for _, want := range []string{
		"&lt;b&gt;Loja &amp; &#34;Cia&#34;&lt;/b&gt;",
		"Tela &lt;i&gt;OLED&lt;/i&gt; &amp; LCD",
		"🚚 Enviado → ❌ Cancelado",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("mensagem sem %q:\n%s", want, message)
		}
	}
}

func TestNotifyBuyerOrderStatusUpdateSkipsWithoutTokenOrChat(t *testing.T) {
	api := &API{}
	api.notifyBuyerOrderStatusUpdate(context.Background(), "111", "msg")

	api.config.TelegramBotToken = "token-de-teste"
	api.notifyBuyerOrderStatusUpdate(context.Background(), "", "msg")
	api.notifyBuyerOrderStatusUpdate(context.Background(), "111", "   ")
}

func makeTestJWT(t *testing.T, secret string, podeVender, isAdmin bool) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":          "10",
		"nome":        "Loja Teste",
		"pode_vender": podeVender,
		"is_admin":    isAdmin,
		"exp":         time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestUpdateSupplierOrderValidation(t *testing.T) {
	const secret = "test-secret"
	handler := New(nil, config.Config{JWTSecret: secret})

	t.Run("rejeita usuário sem permissão de venda", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPatch, "/enitime/pedidos-fornecedor", strings.NewReader(`{"id":1,"status":"enviado"}`))
		request.Header.Set("Authorization", "Bearer "+makeTestJWT(t, secret, false, false))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusForbidden, response.Body.String())
		}
	})

	t.Run("rejeita status inválido", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPatch, "/enitime/pedidos-fornecedor", strings.NewReader(`{"id":1,"status":"desconhecido"}`))
		request.Header.Set("Authorization", "Bearer "+makeTestJWT(t, secret, true, false))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
		}
	})

	t.Run("rejeita id inválido", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPatch, "/enitime/pedidos-fornecedor", strings.NewReader(`{"id":0,"status":"enviado"}`))
		request.Header.Set("Authorization", "Bearer "+makeTestJWT(t, secret, true, false))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
		}
	})
}
