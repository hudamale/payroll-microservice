package payroll

import (
	"testing"

	"github.com/hudamale/payroll-microservice/pkg/database"
)

func setupService(t *testing.T) *Service {
	db := database.Connect() // conectar a DB de prueba
	if db == nil {
		t.Fatal("failed to connect to test DB")
	}
	return NewService(db)
}

func TestCreateListGetDelete(t *testing.T) {
	service := setupService(t)

	// 1. Crear un payroll
	p, err := service.Create(1, 1200000, "2026-03-01")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if p.ID == 0 {
		t.Fatalf("expected ID > 0")
	}

	// 2. Listar payrolls
	list, err := service.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(list) == 0 {
		t.Fatalf("expected non-empty list")
	}

	// 3. Obtener por ID
	got, err := service.Get(p.ID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.ID != p.ID {
		t.Errorf("expected ID %d got %d", p.ID, got.ID)
	}

	// 4. Borrar
	if err := service.Delete(p.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// 5. Verificar que no existe
	_, err = service.Get(p.ID)
	if err == nil {
		t.Fatalf("expected error after delete")
	}
}
