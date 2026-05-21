package httpapi

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type registerRequest struct {
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	DisplayName string `json:"displayName" binding:"required"`
}

type createConversationRequest struct {
	Type      string  `json:"type" binding:"required,oneof=direct group"`
	Title     string  `json:"title"`
	MemberIDs []int64 `json:"memberIDs" binding:"required"`
}

type sendMessageRequest struct {
	ClientMessageID string         `json:"clientMessageID" binding:"required"`
	Kind            string         `json:"kind" binding:"required,oneof=text image system custom"`
	Body            string         `json:"body"`
	BodyJSON        map[string]any `json:"bodyJSON"`
}
