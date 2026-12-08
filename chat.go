package protocol

// SignedChat is a chat message together with the signature that proves where it came from.
type SignedChat struct {
	// KeyID identifies the key the message was signed with.
	KeyID string
	// SenderID identifies the sender of the message.
	SenderID string
	// MessageID identifies the message.
	MessageID string
	// ScanText is the text of the message as it was checked.
	ScanText string
	// RedactedText is the text of the message with any blocked parts removed.
	RedactedText string
	// AuthorName is the name shown as the author of the message.
	AuthorName string
	// Signature is the signature over the message.
	Signature string
}

// Marshal encodes/decodes a SignedChat.
func (x *SignedChat) Marshal(r IO) {
	r.String(&x.KeyID)
	r.String(&x.SenderID)
	r.String(&x.MessageID)
	r.String(&x.ScanText)
	r.String(&x.RedactedText)
	r.String(&x.AuthorName)
	r.String(&x.Signature)
}

// ChatFormatting holds optional text shown around the author's name and the message of a chat message.
type ChatFormatting struct {
	// NamePrefix is shown before the author's name.
	NamePrefix Optional[string]
	// NamePostfix is shown after the author's name.
	NamePostfix Optional[string]
	// MessagePrefix is shown before the message.
	MessagePrefix Optional[string]
	// MessagePostfix is shown after the message.
	MessagePostfix Optional[string]
}

// Marshal encodes/decodes a ChatFormatting.
func (x *ChatFormatting) Marshal(r IO) {
	OptionalFunc(r, &x.NamePrefix, r.String)
	OptionalFunc(r, &x.NamePostfix, r.String)
	OptionalFunc(r, &x.MessagePrefix, r.String)
	OptionalFunc(r, &x.MessagePostfix, r.String)
}
