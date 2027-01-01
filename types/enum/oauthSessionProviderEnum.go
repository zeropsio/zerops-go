// Generated ZEROPS sdk

package enum

type OauthSessionProviderEnum string

const (
	OauthSessionProviderEnumGoogle = OauthSessionProviderEnum("google")
	OauthSessionProviderEnumX      = OauthSessionProviderEnum("x")
)

func NewOauthSessionProviderEnumFromString(value string) (out OauthSessionProviderEnum, err error) {
	return OauthSessionProviderEnum(value), nil
}

func (enum OauthSessionProviderEnum) String() string {
	return string(enum)
}

func (enum OauthSessionProviderEnum) Native() string {
	return string(enum)
}

func (enum OauthSessionProviderEnum) Values() []OauthSessionProviderEnum {
	return OauthSessionProviderEnumAll()
}

func (enum OauthSessionProviderEnum) PublicValues() []OauthSessionProviderEnum {
	return OauthSessionProviderEnumAllPublic()
}

func (enum OauthSessionProviderEnum) PrivateValues() []OauthSessionProviderEnum {
	return OauthSessionProviderEnumAllPrivate()
}

func (enum OauthSessionProviderEnum) DefaultValue() OauthSessionProviderEnum {
	return OauthSessionProviderEnumDefault()
}

func (enum OauthSessionProviderEnum) Is(values ...OauthSessionProviderEnum) bool {
	for _, value := range values {
		if enum == value {
			return true
		}
	}
	return false
}

func OauthSessionProviderEnumAllStrings() []string {
	return []string{
		string(OauthSessionProviderEnumGoogle), string(OauthSessionProviderEnumX),
	}
}

func OauthSessionProviderEnumAll() []OauthSessionProviderEnum {
	return []OauthSessionProviderEnum{
		OauthSessionProviderEnumGoogle, OauthSessionProviderEnumX,
	}
}

func OauthSessionProviderEnumAllPublic() []OauthSessionProviderEnum {
	return []OauthSessionProviderEnum{
		OauthSessionProviderEnumGoogle, OauthSessionProviderEnumX,
	}
}

func OauthSessionProviderEnumAllPrivate() []OauthSessionProviderEnum {
	return []OauthSessionProviderEnum{}
}

func OauthSessionProviderEnumDefault() OauthSessionProviderEnum {
	return ""
}

func (enum OauthSessionProviderEnum) IsGoogle() bool {
	return enum.Is(OauthSessionProviderEnumGoogle)
}

func (enum OauthSessionProviderEnum) IsX() bool {
	return enum.Is(OauthSessionProviderEnumX)
}
