package sensors

import (
	dht11 "esp32_blink/packages/dht11"
	"machine"
)

type SensorData struct {
	Temperature int
	Humidity    int
	Err         error
}

//Считывает данные с датчика DHT11, используя кастомный драйвер
func ReadDHT11(pin machine.Pin) SensorData {
	temperature, humidity, err := dht11.Read(pin)
	return SensorData{
		Temperature: temperature,
		Humidity:    humidity,
		Err:         err,
	}
}
