// Generated ZEROPS sdk

package output

import (
	"strconv"

	"github.com/zeropsio/zerops-go/types"
)

var _ strconv.NumError

type ClientAutoScalingTrimProfile struct {
	Id                types.String      `json:"id"`
	CustomAutoscaling CustomAutoscaling `json:"customAutoscaling"`
	ClientLimits      ClientLimits      `json:"clientLimits"`
}
