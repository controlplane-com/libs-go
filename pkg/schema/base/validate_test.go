package base

import (
	"testing"

	"github.com/controlplane-com/libs-go/pkg/schema/validate"
)

func TestBaseNameRule(t *testing.T) {
	r := Name("").ValidationRule()
	s := validate.ObjectSchema(validate.Object(map[string]*validate.Rule{"n": r}))
	if err := s.ApplyCtx(map[string]any{"n": "Bad_Name"}, &validate.Context{}, validate.Prefs{}); err == nil {
		t.Fatal("expected invalid name to be rejected")
	}
	if err := s.ApplyCtx(map[string]any{"n": "good-name"}, &validate.Context{}, validate.Prefs{}); err != nil {
		t.Fatalf("valid name rejected: %v", err)
	}
}

func TestBaseLocalLinkExpandAndKind(t *testing.T) {
	// base.LocalLink expands; composing ToKind("location") kind-checks — the
	// pattern gvc.LocationLink will use.
	r := LocalLinkRule().Custom(ToKind("location"))
	s := validate.ObjectSchema(validate.Object(map[string]*validate.Rule{"link": r}))
	ctx := &validate.Context{Org: "o1"}
	// //location/foo expands to /org/o1/location/foo and passes the location kind.
	obj := map[string]any{"link": "//location/foo"}
	if err := s.ApplyCtx(obj, ctx, validate.Prefs{}); err != nil {
		t.Fatalf("valid location link rejected: %v", err)
	}
	if obj["link"] != "/org/o1/location/foo" {
		t.Fatalf("link not expanded: %v", obj["link"])
	}
	// a secret link fails the location kind check.
	if err := s.ApplyCtx(map[string]any{"link": "//secret/foo"}, ctx, validate.Prefs{}); err == nil {
		t.Fatal("expected wrong-kind link to be rejected")
	}
}

func TestBaseLocalLinkRefusesDotSegments(t *testing.T) {
	s := validate.ObjectSchema(validate.Object(map[string]*validate.Rule{"link": LocalLinkRule()}))
	ctx := &validate.Context{Org: "attacker", Gvc: "g"}
	for _, link := range []string{
		"//cloudaccount/../../victim/cloudaccount/acc",
		"/org/attacker/cloudaccount/../../victim/cloudaccount/acc",
		"//secret/./x",
		"//cloudaccount/%2e%2e/%2e%2e/victim/cloudaccount/acc",
		"//cloudaccount/.%2e/x",
		`//cloudaccount/..\..\victim`,
		"//cloudaccount/.\t./.\n./victim/cloudaccount/x",
		"//cloudaccount/x/..\x01",
	} {
		if err := s.ApplyCtx(map[string]any{"link": link}, ctx, validate.Prefs{}); err == nil {
			t.Errorf("%s: expected to be refused", link)
		}
	}
	for _, link := range []string{"//cloudaccount/acc", "//secret/a.b", "//cloudaccount/..acc", "/org/attacker/secret/x"} {
		if err := s.ApplyCtx(map[string]any{"link": link}, ctx, validate.Prefs{}); err != nil {
			t.Errorf("%s: rejected: %v", link, err)
		}
	}
}

func TestBaseImageLinkRefusesDotSegments(t *testing.T) {
	for _, link := range []string{"/org/attacker/image/../../victim/image/x:1", "//image/%2E%2E/x:1", `//image/..\x:1`} {
		if _, err := ExpandImageLink(link, "attacker", "g"); err == nil {
			t.Errorf("%s: expected to be refused", link)
		}
	}
	for _, link := range []string{"//image/x:1.2", "/org/attacker/image/x:1", "nginx:1.25"} {
		if _, err := ExpandImageLink(link, "attacker", "g"); err != nil {
			t.Errorf("%s: rejected: %v", link, err)
		}
	}
}

func TestBaseTagsCustom(t *testing.T) {
	r := Tags(nil).ValidationRule()
	s := validate.ObjectSchema(validate.Object(map[string]*validate.Rule{"tags": r}))
	// bool coerces to string, null dropped.
	obj := map[string]any{"tags": map[string]any{"a": true, "b": nil, "c": "x"}}
	if err := s.ApplyCtx(obj, &validate.Context{}, validate.Prefs{}); err != nil {
		t.Fatalf("valid tags rejected: %v", err)
	}
	tags := obj["tags"].(map[string]any)
	if tags["a"] != "true" {
		t.Fatalf("bool tag not coerced: %v", tags["a"])
	}
	if _, ok := tags["b"]; ok {
		t.Fatal("null tag not dropped")
	}
}
