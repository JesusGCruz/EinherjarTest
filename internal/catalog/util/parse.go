package util

import (
	"strconv"

	"code.nochebuena.dev/einherjar/core/xerrors"
)

// Convierte un string a un int64, 
// devuelve el error envuelto en un xerrors
func ParseInt(str string) (int64, error) {
	n, err := strconv.ParseInt(str, 0, 0)
	if err != nil {
		return 0, xerrors.Wrap(xerrors.ErrInvalidInput, "numero invalido", err)
	}
	return n, nil
}
