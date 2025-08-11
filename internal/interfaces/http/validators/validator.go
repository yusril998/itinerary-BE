package validators

import (
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	entranslations "github.com/go-playground/validator/v10/translations/en"
	idtranslations "github.com/go-playground/validator/v10/translations/id"
)

type ValidatorInterface interface {
	ValidateErrorsAsMap(s interface{}, trans ut.Translator) map[string]string
	ValidateErrorsAsList(s interface{}, trans ut.Translator) []string
	GetTranslator(lang string) ut.Translator
}

type Validator struct {
	Validate     *validator.Validate
	Universal    *ut.UniversalTranslator
	Translations map[string]ut.Translator
}

func InitValidator() ValidatorInterface {
	validate := validator.New(validator.WithRequiredStructEnabled())

	// Setup locales
	enLocale := en.New()
	idLocale := id.New()

	uni := ut.New(enLocale, idLocale)

	// Setup translators
	translators := make(map[string]ut.Translator)

	for _, lang := range []string{"en", "id"} {
		trans, _ := uni.GetTranslator(lang)

		switch lang {
		case "en":
			_ = entranslations.RegisterDefaultTranslations(validate, trans)
		case "id":
			_ = idtranslations.RegisterDefaultTranslations(validate, trans)
		}

		translators[lang] = trans
	}

	return &Validator{
		Validate:     validate,
		Universal:    uni,
		Translations: translators,
	}
}

func (v *Validator) ValidateErrorsAsMap(s interface{}, trans ut.Translator) map[string]string {
	if err := v.Validate.Struct(s); err != nil {
		errs := make(map[string]string)
		for _, e := range err.(validator.ValidationErrors) {
			errs[e.Field()] = e.Translate(trans)
		}
		return errs
	}
	return nil
}

func (v *Validator) ValidateErrorsAsList(s interface{}, trans ut.Translator) []string {
	if err := v.Validate.Struct(s); err != nil {
		var errs []string
		for _, e := range err.(validator.ValidationErrors) {
			errs = append(errs, e.Translate(trans))
		}
		return errs
	}

	return nil
}

func (v *Validator) GetTranslator(lang string) ut.Translator {
	trans, ok := v.Translations[lang]
	if !ok {
		trans = v.Translations["en"]
	}
	return trans
}
