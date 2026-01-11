package utils

import (
	"errors"
	//"fmt"
	"net/smtp"
)

func SendMail(email, otp string) error {
	cfg := PickSMTP(email)

	// // Temporary dev helper: print OTP to container logs instead of sending email------------(@atharva here; remove the code between the lines)--------
	//     fmt.Printf("DEBUG OTP for %s: %s\n", email, otp)

	//     // Keep original behavior disabled during testing ---------------------------------------------also change this before prod (remove nil)
	//     if false {
	//         return errors.New("smtp disabled in debug")
	//     }
	//     return nil
	// //-------------------------------------------------------------------------------------------------------------------------------------------------
	auth := smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)

	if cfg.Host == "" || cfg.User == "" || cfg.Pass == "" {
		return errors.New("smtp config missing")
	}

	msg := []byte(
		"Subject: Devsoc Login OTP\n" +
			"\r\n" +
			"Your OTP for DEVSOC portal is: " + otp + "\n" +
			"Valid for 5 minutes.",
	)

	return smtp.SendMail(
		cfg.Host+":"+cfg.Port,
		auth,
		cfg.User,
		[]string{email},
		msg,
	)
	//fmt .Println( otp)
	//return nil
}