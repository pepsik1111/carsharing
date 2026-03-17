package main

import (
	"crypto/tls"
	"fmt"

	"gopkg.in/gomail.v2"
)

func sendMail(to string) {
	// Настройки отправителя
	from := "senki2006tt@gmail.com"
	password := "hqbvgbkiycdiokix" // Вставь сюда 16 символов без пробелов

	m := gomail.NewMessage()
	m.SetHeader("From", from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Каршеринг: Бронирование успешно!")

	// Текст письма можно сделать красивее
	m.SetBody("text/plain", "Поздравляем! Вы успешно арендовали автомобиль. Приятной поездки!")

	d := gomail.NewDialer("smtp.gmail.com", 587, from, password)

	// Это важно для локальной разработки, чтобы не ругался на сертификаты
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	if err := d.DialAndSend(m); err != nil {
		fmt.Println("❌ Ошибка отправки письма:", err)
	} else {
		fmt.Println("✅ Письмо успешно отправлено на", to)
	}
}
