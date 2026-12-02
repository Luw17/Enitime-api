package handlers

import (
	"context"
	"fmt"
	"html"
	"log"
	"strings"
)

var validOrderStatuses = map[string]struct{}{
	"pendente":  {},
	"enviado":   {},
	"concluido": {},
	"cancelado": {},
}

func isValidOrderStatus(status string) bool {
	_, ok := validOrderStatuses[status]
	return ok
}

func orderStatusLabel(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pendente":
		return "⏳ Pendente"
	case "enviado":
		return "🚚 Enviado"
	case "concluido":
		return "✅ Concluído"
	case "cancelado":
		return "❌ Cancelado"
	case "atendido":
		return "✅ Atendido"
	default:
		trimmed := strings.TrimSpace(status)
		if trimmed == "" {
			return "Não informado"
		}
		return html.EscapeString(trimmed)
	}
}

func orderStatusDetail(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pendente":
		return "Seu pedido está com status pendente e aguardando processamento da loja."
	case "enviado":
		return "Sua peça foi enviada para entrega!"
	case "concluido":
		return "Seu pedido foi concluído. Obrigado pela compra!"
	case "cancelado":
		return "Seu pedido foi cancelado pela loja. Em caso de dúvidas, entre em contato com o fornecedor."
	default:
		return "Houve uma atualização no seu pedido."
	}
}

// buildOrderStatusUpdateMessage monta a mensagem HTML do Telegram avisando o comprador sobre a
// atualização de status do pedido.
func buildOrderStatusUpdateMessage(order map[string]any, previousStatus, newStatus, supplierName string) string {
	var builder strings.Builder

	orderID := asString(order["id"])
	if orderID != "" {
		builder.WriteString("📦 <b>Atualização no seu pedido #" + html.EscapeString(orderID) + "</b>\n\n")
	} else {
		builder.WriteString("📦 <b>Atualização no seu pedido</b>\n\n")
	}

	if name := strings.TrimSpace(supplierName); name != "" {
		builder.WriteString("🏪 <b>Loja:</b> " + html.EscapeString(name) + "\n")
	}

	if description := truncateRunes(asString(order["descricao_peca"]), maxCheckoutDescription); description != "" {
		itemLine := html.EscapeString(description)
		if quantity, ok := numberValue(order["quantidade"]); ok && quantity > 0 {
			itemLine = fmt.Sprintf("%dx %s", int64(quantity), itemLine)
		}
		builder.WriteString("🔧 <b>Peça:</b> " + itemLine + "\n")
	}

	prev := strings.TrimSpace(previousStatus)
	if prev != "" && !strings.EqualFold(prev, newStatus) {
		builder.WriteString("🔄 <b>Status:</b> " + orderStatusLabel(prev) + " → " + orderStatusLabel(newStatus) + "\n")
	} else {
		builder.WriteString("🔄 <b>Novo status:</b> " + orderStatusLabel(newStatus) + "\n")
	}

	builder.WriteString("\n" + orderStatusDetail(newStatus))
	return strings.TrimRight(builder.String(), "\n")
}

// notifyBuyerOrderStatusUpdate envia ao comprador, no Telegram, a notificação de atualização do
// pedido. Usa contexto desvinculado da requisição para não bloquear nem falhar a atualização.
func (api *API) notifyBuyerOrderStatusUpdate(ctx context.Context, buyerChatID, message string) {
	if api.config.TelegramBotToken == "" || buyerChatID == "" || strings.TrimSpace(message) == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkoutNotifyTimeout)
	defer cancel()
	if err := api.sendTelegramMessage(ctx, buyerChatID, message, "HTML", nil); err != nil {
		log.Printf("send order status update to buyer (%s): %v", buyerChatID, err)
	}
}
