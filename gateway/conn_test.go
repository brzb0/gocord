package gateway

import (
	"testing"

	"github.com/gorilla/websocket"
)

func TestStaleSessionCodes(t *testing.T) {
	c := NewConn("tok", defaultGatewayURL, 0, nil, NewDispatcher())
	c.sessionID = "sess"
	c.resumeURL = "wss://x"
	c.seq.Store(42)
	if !c.staleSession(&websocket.CloseError{Code: 4007}) {
		t.Fatal("4007 deberia limpiar la sesion")
	}
	if c.sessionID != "" || c.resumeURL != "" || c.Seq() != 0 {
		t.Fatal("sesion no limpiada")
	}
	c.sessionID = "sess"
	c.resumeURL = "wss://x"
	if !c.staleSession(&websocket.CloseError{Code: 4009}) {
		t.Fatal("4009 deberia limpiar la sesion")
	}
	if c.sessionID != "" || c.resumeURL != "" {
		t.Fatal("sesion no limpiada en 4009")
	}
	c.sessionID = "sess"
	c.resumeURL = "wss://x"
	if c.staleSession(&websocket.CloseError{Code: 4004}) {
		t.Fatal("4004 es fatal, no stale: no debe limpiar aqui")
	}
	if c.sessionID != "sess" || c.resumeURL != "wss://x" {
		t.Fatal("fatal no debe tocar la sesion en staleSession")
	}
	c.sessionID = "sess"
	if c.staleSession(&websocket.CloseError{Code: 4000}) {
		t.Fatal("4000 no deberia limpiar la sesion")
	}
	if c.sessionID != "sess" {
		t.Fatal("sesion tocada por error transitorio")
	}
}

func TestValidGatewayURL(t *testing.T) {
	if !validGatewayURL("wss://gateway.discord.gg") {
		t.Fatal("rechaza URL valida")
	}
	if !validGatewayURL("wss://us872.gateway.discord.gg") {
		t.Fatal("rechaza subdominio valido")
	}
	if !validGatewayURL("wss://gateway.discord.gg:443") {
		t.Fatal("rechaza host valido con puerto")
	}
	if !validGatewayURL("WSS://GATEWAY.DISCORD.GG") {
		t.Fatal("rechaza mayusculas")
	}
	for _, bad := range []string{
		"https://gateway.discord.gg",
		"wss://evil.com",
		"wss://gateway.discord.gg.evil.com",
		"wss://user@gateway.discord.gg",
		"",
	} {
		if validGatewayURL(bad) {
			t.Fatalf("acepta URL mala: %q", bad)
		}
	}
}
