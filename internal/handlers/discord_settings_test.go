package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiscordSettingsRequestAcceptsTransactionAlertEnabled(t *testing.T) {
	r := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"transaction_alert_enabled":true}`))
	var req discordSettingsPutRequest
	if err := decodeJSON(r, &req); err != nil {
		t.Fatal(err)
	}
	if !req.TransactionAlertEnabled {
		t.Fatal("transaction_alert_enabled was not decoded")
	}
}
