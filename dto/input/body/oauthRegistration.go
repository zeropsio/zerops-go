// Generated ZEROPS sdk

package body

import (
	"encoding/json"
	"strconv"

	"github.com/zeropsio/zerops-go/types"
	"github.com/zeropsio/zerops-go/types/enum"
	"github.com/zeropsio/zerops-go/validator"
)

var _ strconv.NumError
var _ json.Unmarshaler = (*OauthRegistration)(nil)

type OauthRegistration struct {
	Code      types.String               `json:"code"`
	State     types.String               `json:"state"`
	PromoCode types.StringNull           `json:"promoCode"`
	Reference types.StringNull           `json:"reference"`
	App       *enum.UserCreatedByAppEnum `json:"app"`
}

func (dto OauthRegistration) GetCode() types.String {
	return dto.Code
}
func (dto OauthRegistration) GetState() types.String {
	return dto.State
}
func (dto OauthRegistration) GetPromoCode() types.StringNull {
	return dto.PromoCode
}
func (dto OauthRegistration) GetReference() types.StringNull {
	return dto.Reference
}
func (dto OauthRegistration) GetApp() *enum.UserCreatedByAppEnum {
	return dto.App
}

func (dto *OauthRegistration) UnmarshalJSON(b []byte) error {
	var aux = struct {
		Code      *types.String
		State     *types.String
		PromoCode types.StringNull
		Reference types.StringNull
		App       *enum.UserCreatedByAppEnum
	}{}
	err := json.Unmarshal(b, &aux)
	if err != nil {
		return validator.JsonValidation("OauthRegistration", err)
	}
	var errorList validator.ErrorList
	if aux.Code == nil {
		errorList = errorList.With(validator.NewError("code", "field is required"))
	}
	if aux.State == nil {
		errorList = errorList.With(validator.NewError("state", "field is required"))
	}
	if errorList != nil {
		return errorList.GetError()
	}
	dto.Code = *aux.Code
	dto.State = *aux.State
	dto.PromoCode = aux.PromoCode
	dto.Reference = aux.Reference
	dto.App = aux.App

	return nil
}
