package analytics

import "testing"

func TestValidEvent(t *testing.T) {
	if !ValidEvent(EventDocumentUploaded) {
		t.Fatal("document_uploaded must be allowed")
	}
	if ValidEvent("patient_value") {
		t.Fatal("unknown event must be rejected")
	}
}

func TestSanitizeDropsUnsafeProps(t *testing.T) {
	got := Sanitize(map[string]any{
		"mime":       "application/pdf",
		"count":      9,
		"empty":      false,
		"value":      "5,4",
		"question":   "что со мной",
		"patient_id": 42,
	})
	if len(got) != 3 {
		t.Fatalf("sanitized props = %#v, want 3 safe keys", got)
	}
	if _, ok := got["value"]; ok {
		t.Error("medical value must be dropped")
	}
	if _, ok := got["question"]; ok {
		t.Error("free text must be dropped")
	}
	if got["mime"] != "application/pdf" || got["count"] != 9 {
		t.Errorf("safe props changed: %#v", got)
	}
}
