// Generated ZEROPS sdk

package enum

type OauthSessionActionEnum string

const (
	OauthSessionActionEnumRegistration = OauthSessionActionEnum("REGISTRATION")
	OauthSessionActionEnumLogin        = OauthSessionActionEnum("LOGIN")
)

func NewOauthSessionActionEnumFromString(value string) (out OauthSessionActionEnum, err error) {
	return OauthSessionActionEnum(value), nil
}

func (enum OauthSessionActionEnum) String() string {
	return string(enum)
}

func (enum OauthSessionActionEnum) Native() string {
	return string(enum)
}

func (enum OauthSessionActionEnum) Values() []OauthSessionActionEnum {
	return OauthSessionActionEnumAll()
}

func (enum OauthSessionActionEnum) PublicValues() []OauthSessionActionEnum {
	return OauthSessionActionEnumAllPublic()
}

func (enum OauthSessionActionEnum) PrivateValues() []OauthSessionActionEnum {
	return OauthSessionActionEnumAllPrivate()
}

func (enum OauthSessionActionEnum) DefaultValue() OauthSessionActionEnum {
	return OauthSessionActionEnumDefault()
}

func (enum OauthSessionActionEnum) Is(values ...OauthSessionActionEnum) bool {
	for _, value := range values {
		if enum == value {
			return true
		}
	}
	return false
}

func OauthSessionActionEnumAllStrings() []string {
	return []string{
		string(OauthSessionActionEnumRegistration), string(OauthSessionActionEnumLogin),
	}
}

func OauthSessionActionEnumAll() []OauthSessionActionEnum {
	return []OauthSessionActionEnum{
		OauthSessionActionEnumRegistration, OauthSessionActionEnumLogin,
	}
}

func OauthSessionActionEnumAllPublic() []OauthSessionActionEnum {
	return []OauthSessionActionEnum{
		OauthSessionActionEnumRegistration, OauthSessionActionEnumLogin,
	}
}

func OauthSessionActionEnumAllPrivate() []OauthSessionActionEnum {
	return []OauthSessionActionEnum{}
}

func OauthSessionActionEnumDefault() OauthSessionActionEnum {
	return ""
}

func (enum OauthSessionActionEnum) IsRegistration() bool {
	return enum.Is(OauthSessionActionEnumRegistration)
}

func (enum OauthSessionActionEnum) IsLogin() bool {
	return enum.Is(OauthSessionActionEnumLogin)
}
