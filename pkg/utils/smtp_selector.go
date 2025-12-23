package utils

import (
	"hash/fnv"
	"os"
	"strconv"
)

type SMTPConfig struct {
	Host string
	Port string
	User string
	Pass string
}

func PickSMTP(email string) SMTPConfig {
	h := fnv.New32a()
	h.Write([]byte(email))

	count, _ := strconv.Atoi(os.Getenv("SMTP_ACCOUNTS"))
	if count == 0 {
		count = 1
	}

	idx := int(h.Sum32() % uint32(count))

	prefix := "SMTP_" + strconv.Itoa(idx) + "_"

	return SMTPConfig{
		Host: os.Getenv(prefix + "HOST"),
		Port: os.Getenv(prefix + "PORT"),
		User: os.Getenv(prefix + "USER"),
		Pass: os.Getenv(prefix + "PASS"),
	}
}
