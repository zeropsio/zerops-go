// Generated ZEROPS sdk

package output

import (
	"strconv"

	"github.com/zeropsio/zerops-go/types"
)

var _ strconv.NumError

type ClientLimits struct {
	MaxProjectCount                types.IntNull `json:"maxProjectCount"`
	MaxServiceStackCountPerProject types.IntNull `json:"maxServiceStackCountPerProject"`
	MaxObjectStorageDiskGBytes     types.IntNull `json:"maxObjectStorageDiskGBytes"`
}
