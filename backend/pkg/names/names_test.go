package names

import (
	"errors"
	"testing"
)

func TestNormalise(t *testing.T) {
	p, err := Normalise("  wanjiru ", "muthoni  wa  njeri", "KAMAU")
	if err != nil {
		t.Fatal(err)
	}
	if p.First != "Wanjiru" || p.Middle != "Muthoni Wa Njeri" || p.Last != "Kamau" {
		t.Fatalf("parts: %+v", p)
	}
	if got := p.Display(); got != "Wanjiru Muthoni Wa Njeri Kamau" {
		t.Fatalf("display: %q", got)
	}
}

func TestNormaliseRequiresFirstAndLast(t *testing.T) {
	for _, f := range [][3]string{{"", "a", "b"}, {"a", "", ""}} {
		if _, err := Normalise(f[0], f[1], f[2]); err == nil {
			t.Fatalf("expected error for %v", f)
		}
	}
	if _, err := Normalise("a", "", "b"); err != nil {
		t.Fatal(err)
	}
}

func TestDisplayDropsEmptyMiddle(t *testing.T) {
	p := MustNormalise("john", "", "doe")
	if got := p.Display(); got != "John Doe" {
		t.Fatalf("display: %q", got)
	}
	if got := p.Short(); got != "John D." {
		t.Fatalf("short: %q", got)
	}
	if got := p.Initials(); got != "JD" {
		t.Fatalf("initials: %q", got)
	}
}

func TestTitleKeepsApostrophesAndHyphens(t *testing.T) {
	p := MustNormalise("o'chieng", "", "waithera-njeri")
	if p.First != "O'chieng" || p.Last != "Waithera-Njeri" {
		t.Fatalf("parts: %+v", p)
	}
}

func TestPhoneKE(t *testing.T) {
	for _, in := range []string{
		"+254712345678", "254712345678", "00254712345678",
		"0712 345 678", "0712-345-678", "(0712) 345.678", "712345678",
		"+254 712 345 678", "0110123456", "110123456",
	} {
		got, err := PhoneKE(in)
		want := "+254712345678"
		if in == "0110123456" || in == "110123456" {
			want = "+254110123456"
		}
		if err != nil || got != want {
			t.Fatalf("PhoneKE(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestPhoneKERejects(t *testing.T) {
	for _, in := range []string{
		"", "0712", "07123456789", "+25471234567a", "0812345678",
		"+254212345678", "+447700900123", "abc", "+254 712 345 6789",
	} {
		if _, err := PhoneKE(in); !errors.Is(err, ErrInvalidPhone) {
			t.Fatalf("PhoneKE(%q) err = %v, want ErrInvalidPhone", in, err)
		}
	}
}
