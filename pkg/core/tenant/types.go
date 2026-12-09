package tenant

type tenantReferrer interface {
	GetTenantName() string
}
