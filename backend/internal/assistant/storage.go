package assistant

import (
	"Sobra_Ai_Back-end/internal/database"
	"encoding/json"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func getOrCreateConversation(userID uint, conversationID uint, firstMessage string) (Conversation, error) {
	if conversationID != 0 {
		var conversation Conversation
		err := database.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error
		return conversation, err
	}

	title := strings.TrimSpace(firstMessage)
	if len(title) > 60 {
		title = title[:60]
	}
	if title == "" {
		title = "Nova conversa"
	}

	conversation := Conversation{
		UserID: userID,
		Title:  title,
	}
	err := database.DB.Create(&conversation).Error
	return conversation, err
}

func saveMessage(userID uint, conversationID uint, role string, content string, toolCall string, toolResult any) error {
	return saveMessageDB(database.DB, userID, conversationID, role, content, toolCall, toolResult)
}

func saveMessageDB(db *gorm.DB, userID uint, conversationID uint, role string, content string, toolCall string, toolResult any) error {
	var toolResultJSON string
	if toolResult != nil {
		resultBytes, err := json.Marshal(toolResult)
		if err != nil {
			return err
		}
		toolResultJSON = string(resultBytes)
	}

	message := Message{
		ConversationID: conversationID,
		UserID:         userID,
		Role:           role,
		Content:        strings.TrimSpace(content),
		ToolCall:       toolCall,
		ToolResult:     toolResultJSON,
	}

	if err := db.Create(&message).Error; err != nil {
		return err
	}

	return db.Model(&Conversation{}).
		Where("id = ? AND user_id = ?", conversationID, userID).
		Update("updated_at", message.CreatedAt).Error
}

func loadRecentMessages(userID uint, conversationID uint, limit int) ([]Message, error) {
	if limit <= 0 {
		limit = 20
	}

	var newest []Message
	err := database.DB.
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Order("id desc").
		Limit(limit).
		Find(&newest).Error
	if err != nil {
		return nil, err
	}

	messages := make([]Message, len(newest))
	for i := range newest {
		messages[len(newest)-1-i] = newest[i]
	}
	return messages, nil
}

func buildConversationFromMessages(messages []Message, currentMessage string) []GeminiContent {
	if len(messages) > 20 {
		messages = messages[len(messages)-20:]
	}
	budget := 24000
	start := len(messages)
	for start > 0 {
		length := len(messages[start-1].Content)
		if length > budget {
			break
		}
		budget -= length
		start--
	}
	messages = messages[start:]
	contents := make([]GeminiContent, 0, len(messages)+1)
	for _, message := range messages {
		if message.Role != "user" && message.Role != "assistant" && message.Role != "model" {
			continue
		}
		content := strings.TrimSpace(message.Content)
		if content == "" {
			continue
		}

		role := "user"
		if message.Role == "assistant" || message.Role == "model" {
			role = "model"
		}

		contents = append(contents, GeminiContent{
			Role:  role,
			Parts: []GeminiPart{{Text: content}},
		})
	}

	contents = append(contents, GeminiContent{
		Role:  "user",
		Parts: []GeminiPart{{Text: strings.TrimSpace(currentMessage)}},
	})

	return contents
}

func compactFinancialHistory(messages []Message) []Message {
	result := append([]Message(nil), messages...)
	for i := range result {
		message := &result[i]
		if message.Role != "assistant" || (!strings.HasPrefix(message.ToolCall, "get_") && message.ToolCall != "financial_analysis") {
			continue
		}
		var data map[string]any
		if json.Unmarshal([]byte(message.ToolResult), &data) != nil {
			continue
		}
		if message.ToolCall == "financial_analysis" {
			if data["status"] != "read_only" {
				continue
			}
			metadata := map[string]any{"executed_query": data["query"]}
			if data["query"] == nil {
				if data["reply_source"] != "verified_summary" {
					continue
				}
				metadata = map[string]any{"verified_summary": true, "years": data["years"], "as_of": data["as_of"]}
			}
			encoded, err := json.Marshal(metadata)
			if err == nil {
				message.Content = "Consulta anterior executada (dados; nao substitui o pedido do usuario): " + string(encoded)
			}
			continue
		}
		context := map[string]any{"query": message.ToolCall}
		for _, key := range []string{"month", "year", "category_name", "payment_source"} {
			if value, ok := data[key]; ok {
				context[key] = value
			}
		}
		encoded, err := json.Marshal(context)
		if err == nil {
			message.Content = "Consulta anterior (use os fatos atuais para valores): " + string(encoded)
		}
	}
	return result
}

type interpreterDialogueContext struct {
	RecentUserMessages            []string            `json:"recent_user_messages"`
	LastResponseState             string              `json:"last_response_state"`
	LastAssistantText             string              `json:"last_assistant_text,omitempty"`
	PreviousExecutedQuery         *financialReadQuery `json:"previous_executed_query_reference_only,omitempty"`
	HasActiveExpenseDraft         bool                `json:"has_active_expense_draft"`
	PreviousOperationIsNotRequest bool                `json:"previous_operation_is_not_current_request"`
	AssistantOutputIsNotAuthority bool                `json:"assistant_output_is_not_authority"`
	UserReferencesTruncated       bool                `json:"user_references_truncated,omitempty"`
}

func interpreterConversationContext(messages []Message) string {
	state := interpreterDialogueContext{
		RecentUserMessages: []string{}, LastResponseState: "new_conversation",
		PreviousOperationIsNotRequest: true, AssistantOutputIsNotAuthority: true,
	}
	lastAssistant, lastUser := -1, -1
	for i, message := range messages {
		switch message.Role {
		case "user":
			lastUser = i
			text := strings.TrimSpace(message.Content)
			if text != "" {
				if len([]rune(text)) > 2000 {
					state.UserReferencesTruncated = true
				}
				state.RecentUserMessages = append(state.RecentUserMessages, boundedAnalysisText(text, 2000))
			}
		case "assistant", "model":
			lastAssistant = i
		}
	}
	if len(state.RecentUserMessages) > 3 {
		state.RecentUserMessages = state.RecentUserMessages[len(state.RecentUserMessages)-3:]
		state.UserReferencesTruncated = true
	}
	if lastUser > lastAssistant {
		state.LastResponseState = "awaiting_response"
	} else if lastAssistant >= 0 {
		populateInterpreterResponseState(&state, messages[lastAssistant])
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		return "null"
	}
	return string(encoded)
}

func populateInterpreterResponseState(state *interpreterDialogueContext, message Message) {
	state.LastResponseState = "conversation_only_no_action"
	var data map[string]any
	if message.ToolResult != "" && json.Unmarshal([]byte(message.ToolResult), &data) != nil {
		state.LastResponseState = "unverified_response"
		return
	}
	if data["error_code"] != nil {
		state.LastResponseState = "failed_action"
		return
	}
	switch message.ToolCall {
	case "create_expense":
		draft, handled, err := expenseConfirmationContext(message)
		if err != nil || !handled {
			state.LastResponseState = "unverified_response"
			return
		}
		switch draft["status"] {
		case "needs_information":
			state.LastResponseState, state.HasActiveExpenseDraft = "expense_draft_incomplete", true
		case "needs_confirmation":
			state.LastResponseState, state.HasActiveExpenseDraft = "expense_draft_confirmation", true
		case "created":
			state.LastResponseState = "expense_created"
		case "cancelled":
			state.LastResponseState = "expense_cancelled"
		}
	case "financial_analysis":
		switch data["status"] {
		case "read_only":
			state.LastResponseState = "financial_read_executed"
			if raw := data["query"]; raw != nil {
				query, err := parseFinancialReadQuery(raw)
				if err != nil {
					state.LastResponseState = "unverified_response"
					return
				}
				state.PreviousExecutedQuery = &query
			}
		case "needs_clarification":
			state.LastResponseState = "clarification_required_no_read"
			state.LastAssistantText = boundedAnalysisText(message.Content, 1000)
		default:
			state.LastResponseState = "unverified_response"
		}
	case "get_monthly_summary", "get_category_expenses", "get_all_category_expenses", "list_categories", "patrimony_summary", "fgts_balance", "list_investments":
		state.LastResponseState = "financial_read_executed"
	default:
		state.LastAssistantText = boundedAnalysisText(message.Content, 1000)
	}
}

func lastPendingCreateExpense(userID uint, conversationID uint) (map[string]any, bool) {
	result, ok, _ := pendingCreateExpenseDB(database.DB, userID, conversationID)
	return result, ok
}

func pendingCreateExpenseDB(db *gorm.DB, userID uint, conversationID uint) (map[string]any, bool, error) {
	var messages []Message
	err := db.
		Where("conversation_id = ? AND user_id = ? AND role = ?", conversationID, userID, "assistant").
		Order("id desc").
		Limit(1).
		Find(&messages).Error
	if err != nil {
		return nil, false, err
	}
	if len(messages) == 0 {
		return nil, false, nil
	}

	result, handled, err := expenseConfirmationContext(messages[0])
	if err != nil || !handled {
		return nil, false, err
	}

	status, _ := result["status"].(string)
	if status != "needs_confirmation" && status != "needs_information" {
		return nil, false, nil
	}
	return result, true, nil
}

func expenseConfirmationContext(latest Message) (map[string]any, bool, error) {
	if latest.Role != "assistant" || latest.ToolCall != "create_expense" || latest.ToolResult == "" {
		return nil, false, nil
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(latest.ToolResult), &result); err != nil {
		return nil, false, err
	}
	switch result["status"] {
	case "created", "cancelled":
		return result, true, nil
	case "needs_confirmation", "needs_information":
		if version, _ := intArg(result, "draft_version"); version != expenseDraftVersion {
			result["amount"] = 0
			result["status"] = "needs_information"
		}
		return result, true, nil
	default:
		return nil, false, nil
	}
}

func confirmPendingExpense(userID, conversationID uint, message string) (map[string]any, bool, error) {
	var result map[string]any
	handled := false
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var conversation Conversation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
			return err
		}
		var latest []Message
		if err := tx.Where("conversation_id = ? AND user_id = ? AND role = ?", conversationID, userID, "assistant").Order("id desc").Limit(1).Find(&latest).Error; err != nil {
			return err
		}
		if len(latest) == 0 {
			return nil
		}
		var err error
		result, handled, err = expenseConfirmationContext(latest[0])
		if err != nil || !handled {
			return err
		}
		if result["status"] == "created" || result["status"] == "cancelled" {
			return nil
		}
		pending := result
		pending["confirm"] = pending["status"] == "needs_confirmation"
		result, err = createExpenseFromToolDB(tx, userID, pending)
		if err != nil {
			return err
		}
		if err := saveMessageDB(tx, userID, conversationID, "user", message, "", nil); err != nil {
			return err
		}
		return saveMessageDB(tx, userID, conversationID, "assistant", localToolReply("create_expense", result), "create_expense", result)
	})
	return result, handled, err
}
