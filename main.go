package main

import (
	"esp32_blink/packages/sensors"
	"machine"
	"time"
)

func main() {
	machine.Serial.Configure(machine.UARTConfig{
		BaudRate: 115200,
	})

	pin := machine.Pin(4)
	dataChan := make(chan sensors.SensorData, 1)

	println("Запуск фоновой горутины опроса DHT11...")

	go func() {
		for {
			data := sensors.ReadDHT11(pin)

			select {
			case dataChan <- data:
			default:
			}

			// DHT11 пауза между опросами
			time.Sleep(2 * time.Second)
		}
	}()

	//Выводим данные в консоль
	for data := range dataChan {
		if data.Err != nil {
			print("Ошибка: ")
			println(data.Err.Error())
			continue
		}

		print("Кастомный драйвер -> Температура: ")
		print(data.Temperature)
		print(" °C | Влажность: ")
		print(data.Humidity)
		print("%\r\n")
	}

}
