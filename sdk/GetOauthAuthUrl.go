// Generated ZEROPS sdk

package sdk

import (
	"encoding/json"
	"errors"
	"net/http"

	"net/url"
	"strconv"
	"strings"

	"context"

	"github.com/zeropsio/zerops-go/apiError"
	"github.com/zeropsio/zerops-go/dto/input/path"
	"github.com/zeropsio/zerops-go/dto/input/query"
	"github.com/zeropsio/zerops-go/dto/output"
	"github.com/zeropsio/zerops-go/sdkBase"
)

var _ strconv.NumError

type GetOauthAuthUrlResponse struct {
	success            output.OauthUrl
	err                error
	responseHeaders    http.Header
	responseStatusCode int
}

func (r GetOauthAuthUrlResponse) OutputInterface() (output interface{}, err error) {
	return r.success, r.err
}

func (r GetOauthAuthUrlResponse) Output() (output output.OauthUrl, err error) {
	return r.success, r.err
}

func (r GetOauthAuthUrlResponse) Err() error {
	return r.err
}
func (r GetOauthAuthUrlResponse) Headers() http.Header {
	return r.responseHeaders
}

func (r GetOauthAuthUrlResponse) StatusCode() int {
	return r.responseStatusCode
}

func (h Handler) GetOauthAuthUrl(ctx context.Context, inputDtoPath path.OauthProvider, inputDtoQuery query.OauthUrl) (getOauthAuthUrlResponse GetOauthAuthUrlResponse, err error) {
	u := "/api/rest/public/oauth/" + inputDtoPath.Provider.Native() + "/auth-url"

	var queryParams []string
	{
		param := inputDtoQuery.RedirectUrl.Native()
		queryParams = append(queryParams, "redirectUrl="+url.QueryEscape(param))
	}
	{
		param := inputDtoQuery.Action.Native()
		queryParams = append(queryParams, "action="+url.QueryEscape(param))
	}

	if len(queryParams) > 0 {
		u += "?" + strings.Join(queryParams, "&")
	}

	var response GetOauthAuthUrlResponse
	sdkResponse := sdkBase.Get(
		ctx,
		h.environment,
		u,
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
