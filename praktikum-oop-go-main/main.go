package main

import (
	"fmt"
	"praktikum/bengkel"
)

func main() {
	motor, err := bengkel.NewMotorUnit("B 1234 RLG", "Yamaha Aerox 155", 58.0)
	if err != nil {
		fmt.Println("Gagal membuat unit motor:", err)
		return
	}

	fmt.Println("=== Racing Line Garage ===")
	fmt.Printf("Unit masuk: %s (%s) | Bore awal: %.1f mm | Status: %s\n\n",
		motor.Model(), motor.PlateNumber(), motor.BoreSizeMM(), motor.Status())

	if err := motor.SetBoreUp(70.0); err != nil {
		fmt.Println("[DITOLAK]", err)
	}

	if err := motor.SetBoreUp(63.0); err != nil {
		fmt.Println("[GAGAL]", err)
	} else {
		fmt.Printf("[BERHASIL] Bore-up menjadi %.1f mm\n", motor.BoreSizeMM())
	}

	if err := motor.CompleteService(0); err != nil {
		fmt.Println("[DITOLAK]", err)
	}

	if err := motor.CompleteService(850000); err != nil {
		fmt.Println("[GAGAL]", err)
	} else {
		fmt.Printf("[BERHASIL] Status: %s | Total biaya: Rp%d\n", motor.Status(), motor.TotalFee())
	}
}