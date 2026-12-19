package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_18_140000_create_team_and_system_tables", Run: createTeamAndSystemTables},
	{Name: "2026_12_19_000002_create_eproc_tables", Run: createEprocTables},
	{Name: "2026_12_19_000003_create_procurement_tables", Run: createProcurementTables},
	{Name: "2026_12_19_000004_create_contract_tables", Run: createContractTables},
	{Name: "2026_12_19_000005_create_catalog_tables", Run: createCatalogTables},
	{Name: "2026_12_19_000006_create_directory_tables", Run: createDirectoryTables},
	{Name: "2026_12_19_000007_create_visit_tables", Run: createVisitTables},
	{Name: "2026_12_19_000008_create_marketing_tables", Run: createMarketingTables},
}
