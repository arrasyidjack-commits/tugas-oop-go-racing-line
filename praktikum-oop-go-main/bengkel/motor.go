package bengkel

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinBoreMM = 50.0
	MaxBoreMM = 66.0
)

type MotorUnit struct {
	plateNumber string
	model       string
	boreSizeMM  float64
	status      string
	totalFee    int
}

func NewMotorUnit(plateNumber, model string, initialBoreMM float64) (*MotorUnit, error) {
	plateNumber = strings.TrimSpace(plateNumber)
	model = strings.TrimSpace(model)

	if plateNumber == "" {
		return nil, errors.New("plat nomor tidak boleh kosong")
	}
	if model == "" {
		return nil, errors.New("model motor tidak boleh kosong")
	}
	if initialBoreMM < MinBoreMM || initialBoreMM > MaxBoreMM {
		return nil, fmt.Errorf("ukuran bore awal %.1f mm di luar rentang %.1f-%.1f mm", initialBoreMM, MinBoreMM, MaxBoreMM)
	}

	return &MotorUnit{
		plateNumber: plateNumber,
		model:       model,
		boreSizeMM:  initialBoreMM,
		status:      "dikerjakan",
		totalFee:    0,
	}, nil
}

func (m *MotorUnit) SetBoreUp(newBoreMM float64) error {
	if m.status == "selesai" {
		return errors.New("servis sudah selesai, ukuran bore tidak dapat diubah lagi")
	}
	if newBoreMM < MinBoreMM || newBoreMM > MaxBoreMM {
		return fmt.Errorf("bore-up %.1f mm ditolak: harus di rentang %.1f-%.1f mm", newBoreMM, MinBoreMM, MaxBoreMM)
	}

	m.boreSizeMM = newBoreMM
	return nil
}

func (m *MotorUnit) CompleteService(fee int) error {
	if m.status == "selesai" {
		return errors.New("servis untuk unit ini sudah selesai sebelumnya")
	}
	if fee <= 0 {
		return errors.New("biaya servis harus lebih dari 0")
	}

	m.totalFee = fee
	m.status = "selesai"
	return nil
}

func (m MotorUnit) PlateNumber() string { return m.plateNumber }
func (m MotorUnit) Model() string       { return m.model }
func (m MotorUnit) BoreSizeMM() float64 { return m.boreSizeMM }
func (m MotorUnit) Status() string      { return m.status }
func (m MotorUnit) TotalFee() int       { return m.totalFee }