package tenant

import (
	"fmt"
	"strconv"
	"strings"
)

func formatTenantOperationName(tenantName string, revision int64, suffix string) string {
	seq := strconv.FormatInt(revision, 36)
	if len(seq) > 10 {
		panic("revision overflow")
	}
	return fmt.Sprintf("%s-%s-%s", tenantName, strings.Repeat("0", 10-len(seq))+seq, suffix)
}
