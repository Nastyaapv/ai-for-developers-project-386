package calendar

import "testing"

func TestNormalizeGuestNameAndComment(t *testing.T) {
	if got := NormalizeGuestName("  Иван Петров \t"); got != "Иван Петров" {
		t.Fatalf("NormalizeGuestName = %q", got)
	}
	if got := NormalizeGuestComment("  вопрос  "); got != "вопрос" {
		t.Fatalf("NormalizeGuestComment = %q", got)
	}
}

func TestNormalizeAndValidateEmail(t *testing.T) {
	if got := NormalizeEmail("  Ivan@Example.COM "); got != "ivan@example.com" {
		t.Fatalf("NormalizeEmail = %q", got)
	}
	valid := []string{
		"ivan@example.com",
		"a.b+tag@sub.example.co",
	}
	for _, email := range valid {
		if !IsValidEmail(email) {
			t.Fatalf("expected %q to be valid", email)
		}
	}
	invalid := []string{
		"",
		"ivan",
		"ivan@",
		"@example.com",
		"ivan@example",
		"ivan example@example.com",
		"Иван@example.com",
		"ivan@example.com\n",
	}
	for _, email := range invalid {
		if IsValidEmail(email) {
			t.Fatalf("expected %q to be invalid", email)
		}
	}
	tooLong := make([]byte, 0, 260)
	for len(tooLong) < 250 {
		tooLong = append(tooLong, 'a')
	}
	tooLong = append(tooLong, []byte("@example.com")...)
	if IsValidEmail(string(tooLong)) {
		t.Fatalf("expected email longer than 254 characters to be invalid")
	}
}
