package auth

import "testing"

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "normaliza", input: "  User@Example.COM ", want: "user@example.com"},
		{name: "inválido", input: "no-es-correo", wantErr: true},
		{name: "sin dominio válido", input: "user@example", wantErr: true},
		{name: "dominio con punto final", input: "user@example.", wantErr: true},
		{name: "dominio con doble punto", input: "user@example..com", wantErr: true},
		{name: "con nombre", input: "User <user@example.com>", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeEmail(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizeEmail(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("normalizeEmail(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	if err := validatePassword("12345678"); err != nil {
		t.Fatalf("contraseña válida rechazada: %v", err)
	}
	if err := validatePassword("corta"); err == nil {
		t.Fatal("contraseña corta debería fallar")
	}
}
