package cmdHassio

import (
	"strings"
	"testing"
)

func TestMqttCredentials(t *testing.T) {
	for _, password := range []string{"plain", "with%percent", "with#hash", "with/slash", "with@at", "with space", "with:colon?"} {
		t.Run(password, func(t *testing.T) {
			client := New(Mqtt{ClientId: "test", Username: "user", Password: password, Host: "127.0.0.1", Port: "1"})
			if err := client.GetError(); err != nil {
				t.Fatalf("error = %v, exposes the password: %t", err, strings.Contains(err.Error(), password))
			}
			if err := client.createClientOptions(); err != nil {
				t.Fatal(err)
			}
			if client.clientOptions.Password != password || client.clientOptions.Username != "user" {
				t.Errorf("credentials = %q %q, want %q %q", client.clientOptions.Username, client.clientOptions.Password, "user", password)
			}
			if host := client.clientOptions.Servers[0].Host; host != "127.0.0.1:1" {
				t.Errorf("broker = %q", host)
			}
			if err := client.Connect(); err == nil || strings.Contains(err.Error(), password) {
				t.Errorf("connection error = %v, want one without the password", err)
			}
		})
	}
}
