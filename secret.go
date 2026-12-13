package telegram

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// webhookSecret is the value Telegram sends back with every webhook call, so
// the bot can tell real updates from requests anyone else posts to its URL.
// It is derived from the bot token, so there is nothing extra to configure.
func (c *Client) webhookSecret() string {
	sum := sha256.Sum256([]byte("webhook:" + c.token))
	return hex.EncodeToString(sum[:])
}

// ValidWebhookSecret reports whether got is this bot's webhook secret.
func (c *Client) ValidWebhookSecret(got string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(c.webhookSecret())) == 1
}
