package utils

import (
	"errors"
	"net/smtp"
)

func SendMail(email, otp string) error {
	cfg := PickSMTP(email)

	auth := smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)

	if cfg.Host == "" || cfg.User == "" || cfg.Pass == "" {
		return errors.New("smtp config missing")
	}

	msg := []byte(
		"Subject: OTP\n" +
			"\r\n" +
			"Your OTP is: " + otp + "\n" +
			"Valid for 5 minutes.",
	)

	return smtp.SendMail(
		cfg.Host+":"+cfg.Port,
		auth,
		cfg.User,
		[]string{email},
		msg,
	)
}
