package mapper

import "fmt"

type profileConfig interface {
	register() error
}

func (m *Mapping[D, S]) register() error {
	return registerMapping(m)
}

func NewProfile(mappings ...profileConfig) error {
	for _, mapping := range mappings {
		if mapping == nil {
			continue
		}

		if err := mapping.register(); err != nil {
			return err
		}
	}

	return nil
}

var _ = fmt.Errorf
