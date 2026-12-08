package domain

import (
	"strings"
	"testing"

	"github.com/controlplane-com/libs-go/pkg/schema/validate"
)

func TestPortTlsKeyExchange(t *testing.T) {
	decode := func(ports string) (*DomainSpec, *validate.Error) {
		return validate.Decode[DomainSpec](validate.Bytes(`{"acceptAllHosts":true,"ports":[`+ports+`]}`), &validate.Context{Org: "o", Gvc: "g"}, validate.Prefs{})
	}
	tlsPort := func(tls string) string {
		return `{"number":443,"protocol":"http2","routes":[],"tls":` + tls + `}`
	}
	for _, kx := range []string{"X25519", "X25519MLKEM768"} {
		spec, verr := decode(tlsPort(`{"keyExchange":"` + kx + `"}`))
		if verr != nil {
			t.Errorf("%s: rejected: %v", kx, verr.Details()[0].Message)
			continue
		}
		if got := string(spec.Ports[0].Tls.KeyExchange); got != kx {
			t.Errorf("keyExchange = %q, want %q", got, kx)
		}
	}
	if _, verr := decode(tlsPort(`{"keyExchange":"MLKEM512"}`)); verr == nil {
		t.Error("unknown keyExchange accepted")
	} else if m := verr.Details()[0].Message; !strings.Contains(m, "keyExchange") && !strings.Contains(m, "one of") {
		t.Errorf("unexpected message %q", m)
	}

	spec, verr := decode(tlsPort(`{}`))
	if verr != nil {
		t.Fatalf("empty tls rejected: %v", verr.Details()[0].Message)
	}
	if spec.Ports[0].Tls.KeyExchange != "" {
		t.Errorf("empty tls gained keyExchange %q", spec.Ports[0].Tls.KeyExchange)
	}
	spec, verr = decode(`{"number":443,"protocol":"http2","routes":[]}`)
	if verr != nil {
		t.Fatalf("default tls rejected: %v", verr.Details()[0].Message)
	}
	if spec.Ports[0].Tls == nil || spec.Ports[0].Tls.KeyExchange != "" {
		t.Errorf("default tls = %+v, want present with no keyExchange", spec.Ports[0].Tls)
	}
}
