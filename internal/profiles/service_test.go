package profiles

import (
	"strings"
	"testing"
	"time"

	"alquilerbackend/internal/models"
)

func validProfile() models.UserProfile {
	return models.UserProfile{
		FirstName:        "Ana María",
		PaternalLastName: "García",
		MaternalLastName: "Pérez",
		DNI:              "12345678",
		BirthDate:        time.Date(1995, time.March, 10, 0, 0, 0, 0, time.UTC),
		Phone:            "987654321",
		Address:          "Av. Siempre Viva 123, Lima",
		Occupants:        2,
		Status:           models.ProfileStatusIncomplete,
	}
}

func TestValidateProfileValid(t *testing.T) {
	if err := validateProfile(validProfile()); err != nil {
		t.Fatalf("perfil válido rechazado: %v", err)
	}
}

func TestValidateProfileRejectsDNI(t *testing.T) {
	tests := []struct {
		name string
		dni  string
	}{
		{name: "corto", dni: "1234567"},
		{name: "largo", dni: "123456789"},
		{name: "con letras", dni: "1234567a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			profile := validProfile()
			profile.DNI = tt.dni
			if err := validateProfile(profile); err == nil {
				t.Fatal("DNI inválido debería fallar")
			}
		})
	}
}

func TestValidateProfileRejectsPhone(t *testing.T) {
	tests := []struct {
		name  string
		phone string
	}{
		{name: "vacío", phone: ""},
		{name: "corto", phone: "98765432"},
		{name: "largo", phone: "9876543210"},
		{name: "con letras", phone: "98765432a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			profile := validProfile()
			profile.Phone = tt.phone
			if err := validateProfile(profile); err == nil {
				t.Fatal("celular inválido debería fallar")
			}
		})
	}
}

func TestValidateProfileRejectsInvalidNames(t *testing.T) {
	profile := validProfile()
	profile.FirstName = "Ana1"
	if err := validateProfile(profile); err == nil {
		t.Fatal("nombre con números debería fallar")
	}
}

func TestValidateProfileRequiresAdult(t *testing.T) {
	profile := validProfile()
	profile.BirthDate = time.Date(2012, time.January, 1, 0, 0, 0, 0, time.UTC)
	if err := validateProfile(profile); err == nil {
		t.Fatal("menor de 18 debería fallar")
	}
}

func TestValidateProfileRequiresAddress(t *testing.T) {
	profile := validProfile()
	profile.Address = "abc"
	if err := validateProfile(profile); err == nil {
		t.Fatal("dirección corta debería fallar")
	}
}

func TestApplyStringCollapsesSpaces(t *testing.T) {
	value := "  Ana   María  "
	target := ""
	applyString(&value, &target)
	if target != "Ana María" {
		t.Fatalf("target = %q, want %q", target, "Ana María")
	}
	if strings.Contains(target, "  ") {
		t.Fatal("no deberían quedar espacios dobles")
	}
}

func TestBuildProfileNormalizesAndCompletes(t *testing.T) {
	occupants := 3
	profile, err := BuildProfile(NewProfileInput{
		FirstName:        "  Ana   María ",
		PaternalLastName: " García ",
		MaternalLastName: "Pérez",
		DNI:              "12345678",
		BirthDate:        "1995-03-10",
		Phone:            "987654321",
		Address:          " Av. Siempre Viva 123 ",
		Occupants:        &occupants,
	})
	if err != nil {
		t.Fatalf("BuildProfile: %v", err)
	}
	if profile.FirstName != "Ana María" {
		t.Fatalf("FirstName = %q", profile.FirstName)
	}
	if profile.Address != "Av. Siempre Viva 123" {
		t.Fatalf("Address = %q", profile.Address)
	}
	if profile.Status != "complete" || profile.CompletedAt == nil {
		t.Fatalf("perfil no marcado como completo: %+v", profile)
	}
	if profile.Occupants != 3 {
		t.Fatalf("Occupants = %d", profile.Occupants)
	}
}
