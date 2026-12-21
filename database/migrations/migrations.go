package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_20_233436_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_21_084825_create_study_records_table", Run: createStudyRecordsTable},
}
