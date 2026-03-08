package slack

// EventEnvelope is the outer wrapper sent by the Slack Event API for all
// event callback payloads and the URL-verification challenge.
type EventEnvelope struct {
	Token     string     `json:"token"`
	TeamID    string     `json:"team_id"`
	Type      string     `json:"type"`    // "url_verification" | "event_callback"
	Challenge string     `json:"challenge"` // only for url_verification
	Event     InnerEvent `json:"event"`
}

// InnerEvent holds the fields common to all event types plus the raw
// type discriminator. Specific event types embed or reference this.
type InnerEvent struct {
	Type           string `json:"type"`    // "file_shared" | "app_mention" | ...
	EventTimestamp string `json:"event_ts"`
	UserID         string `json:"user_id"` // for file_shared
	User           string `json:"user"`    // for app_mention
	ChannelID      string `json:"channel_id"` // for file_shared
	Channel        string `json:"channel"`    // for app_mention
	FileID         string `json:"file_id"`    // for file_shared
	Text           string `json:"text"`       // for app_mention
	ThreadTS       string `json:"thread_ts"`  // for threaded mentions
}

// SlashPayload is the form-encoded body Slack POSTs when a slash command
// is invoked. Fields are parsed via r.FormValue in the command handler.
type SlashPayload struct {
	Command     string // e.g. "/screen-resume"
	Text        string // everything after the command
	ChannelID   string
	UserID      string
	ResponseURL string // for delayed responses
	TriggerID   string // for opening modals (future)
	ThreadTS    string // set when command is invoked inside a thread
}

// InteractivePayload is the JSON decoded from the `payload` form field
// that Slack POSTs to /slack/interactive when a user clicks a button or
// selects from a menu.
type InteractivePayload struct {
	Type        string            `json:"type"`        // "block_actions" | "interactive_message"
	CallbackID  string            `json:"callback_id"` // set on legacy attachments
	Actions     []BlockAction     `json:"actions"`
	Channel     InteractiveChannel `json:"channel"`
	User        InteractiveUser    `json:"user"`
	ResponseURL string             `json:"response_url"`
	MessageTS   string             `json:"message_ts"`
}

// BlockAction represents a single action taken within a Block Kit block.
type BlockAction struct {
	ActionID string      `json:"action_id"`
	BlockID  string      `json:"block_id"`
	Type     string      `json:"type"`
	Value    string      `json:"value"`
	SelectedOption *SelectOption `json:"selected_option,omitempty"`
}

// SelectOption is the selected value from a static_select or overflow menu.
type SelectOption struct {
	Text  TextObject `json:"text"`
	Value string     `json:"value"`
}

// TextObject is a Slack Block Kit text element.
type TextObject struct {
	Type string `json:"type"` // "plain_text" | "mrkdwn"
	Text string `json:"text"`
}

// InteractiveChannel carries the channel context from an interactive payload.
type InteractiveChannel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// InteractiveUser carries the user context from an interactive payload.
type InteractiveUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// SlackContext bundles the Slack-specific metadata needed to post a threaded
// reply after evaluation completes. It is passed through the evaluation bridge
// so the message poster knows where to send results.
type SlackContext struct {
	ChannelID string
	ThreadTS  string // post as reply to this message timestamp
	UserID    string
}

// Known event type strings.
const (
	EventTypeURLVerification = "url_verification"
	EventTypeEventCallback   = "event_callback"
	EventTypeFileShared      = "file_shared"
	EventTypeAppMention      = "app_mention"
)

// Known action IDs for interactive components.
const (
	ActionIDSelectPosition      = "select_position"
	ActionIDConfirmRequirements = "confirm_requirements"
	ActionIDCancelRequirements  = "cancel_requirements"
)

// Known callback IDs (used with legacy message attachments if needed).
const (
	CallbackIDPositionSelect   = "position_select"
	CallbackIDReqConfirm       = "req_confirm"
)
