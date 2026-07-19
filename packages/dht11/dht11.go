package dht11

import (
	"errors"
	"machine"
	"time"
)

func Read(pin machine.Pin) (int, int, error) {
	// Старт для датчика
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	pin.Low()
	time.Sleep(18 * time.Millisecond)
	pin.High()
	time.Sleep(40 * time.Microsecond)

	// Переключаем пин на вход
	pin.Configure(machine.PinConfig{Mode: machine.PinInput})

	// Ожидаем ответа от датчика
	if !waitForState(pin, false, 100) {
		return 0, 0, errors.New("timeout_start_low")
	}
	if !waitForState(pin, true, 100) {
		return 0, 0, errors.New("timeout_start_high")
	}

	// Считываем 40 бит (5 байт данных)
	var bits [40]bool
	for i := 0; i < 40; i++ {
		if !waitForState(pin, false, 100) {
			return 0, 0, errors.New("timeout_bit_low")
		}
		if !waitForState(pin, true, 100) {
			return 0, 0, errors.New("timeout_bit_high")
		}

		// Замеряем, сколько времени пин находится в высоком состоянии
		start := time.Now()
		for pin.Get() {
			if time.Since(start) > 100*time.Microsecond {
				break
			}
		}
		// Если высокий уровень длился дольше 40 микросекунд — это логическая "1"
		bits[i] = time.Since(start) > 40*time.Microsecond
	}

	// Переводим массив бит в 5 байт
	var data [5]byte
	for i := 0; i < 40; i++ {
		if bits[i] {
			data[i/8] |= (1 << (7 - (i % 8)))
		}
	}

	// Проверяем контрольную сумму
	if data[4] != (data[0] + data[1] + data[2] + data[3]) {
		return 0, 0, errors.New("checksum_error")
	}

	// DHT11 получаем температуру и влажность
	humidity := int(data[0])
	temperature := int(data[2])

	return temperature, humidity, nil
}

func waitForState(pin machine.Pin, state bool, timeoutUS int) bool {
	start := time.Now()
	for pin.Get() != state {
		if time.Since(start) > time.Duration(timeoutUS)*time.Microsecond {
			return false
		}
	}
	return true
}
