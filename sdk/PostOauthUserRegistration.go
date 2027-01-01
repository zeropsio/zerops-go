// Generated ZEROPS sdk

package sdk

import (
	"encoding/json"
	"errors"
	"net/http"

	"context"

	"github.com/zeropsio/zerops-go/apiError"
	"github.com/zeropsio/zerops-go/dto/input/body"
	"github.com/zeropsio/zerops-go/dto/input/path"
	"github.com/zeropsio/zerops-go/dto/output"
	"github.com/zeropsio/zerops-go/sdkBase"
)

type PostOauthUserRegistrationResponse struct {
	success            output.AuthRegistration
	err                error
	responseHeaders    http.Header
	responseStatusCode int
}

func (r PostOauthUserRegistrationResponse) OutputInterface() (output interface{}, err error) {
	return r.success, r.err
}

func (r PostOauthUserRegistrationResponse) Output() (output output.AuthRegistration, err error) {
	return r.success, r.err
}

func (r PostOauthUserRegistrationResponse) Err() error {
	return r.err
}
func (r PostOauthUserRegistrationResponse) Headers() http.Header {
	return r.responseHeaders
}

func (r PostOauthUserRegistrationResponse) StatusCode() int {
	return r.responseStatusCode
}

func (h Handler) PostOauthUserRegistration(ctx context.Context, inputDtoPath path.OauthProvider, inputDtoBody body.OauthRegistration) (postOauthUserRegistrationResponse PostOauthUserRegistrationResponse, err error) {
	u := "/api/rest/public/oauth/" + inputDtoPath.Provider.Native() + "/user-registration"

	var response PostOauthUserRegistrationResponse
	sdkResponse := sdkBase.Post(
		ctx,
		h.environment,
		u,
		inputDtoBody,
	)
	if sdkResponse.Err != nil {
		return response, sdkResponse.Err
	}
	response.responseHeaders = sdkResponse.HttpResponse.Header
	response.responseStatusCode = sdkResponse.HttpResponse.StatusCode

	decoder := json.NewDecoder(sdkResponse.ResponseData)
	if sdkResponse.HttpResponse.StatusCode < http.StatusMultipleChoices {
		if err := decoder.Decode(&response.success); err != nil {
			return response, err
		}
	} else {
		responseString := sdkResponse.ResponseData.String()
		apiErrorResponse := struct {
			Error apiError.Error `json:"error"`
		}{}
		err := decoder.Decode(&apiErrorResponse)
		if err != nil {
			return response, errors.New(sdkResponse.HttpResponse.Status + ": " + responseString)
		}
		apiErrorResponse.Error.HttpStatusCode = sdkResponse.HttpResponse.StatusCode
		response.err = apiErrorResponse.Error
	}

	return response, nil
}
