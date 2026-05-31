package models

import "beholder/app/internal/constants"

type ServiceSignal struct {
	Id     string
	Signal constants.Signal
}
