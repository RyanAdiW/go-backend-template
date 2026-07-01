package validator

import playground "github.com/go-playground/validator/v10"

type Validator struct {
	validate *playground.Validate
}

func New() *Validator {
	return &Validator{validate: playground.New()}
}

func (v *Validator) Validate(i any) error {
	return v.ValidateStruct(i)
}

func (v *Validator) ValidateStruct(i any) error {
	return v.validate.Struct(i)
}
