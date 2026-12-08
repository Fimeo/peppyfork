package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_07_090000_create_box_settings_table", Run: createBoxSettingsTable},
	{Name: "2026_12_07_090100_create_planning_tables", Run: createPlanningTables},
	{Name: "2026_12_07_090200_create_billing_tables", Run: createBillingTables},
	{Name: "2026_12_07_090300_create_bookings_table", Run: createBookingsTable},
	{Name: "2026_12_07_090400_create_shop_tables", Run: createShopTables},
	{Name: "2026_12_07_090500_create_communication_tables", Run: createCommunicationTables},
	{Name: "2026_12_07_090600_create_staff_tables", Run: createStaffTables},
	{Name: "2026_12_08_090000_add_booking_rules_and_workout_visibility", Run: addBookingRulesAndWorkoutVisibility},
	{Name: "2026_12_08_100000_tie_classes_to_their_template_day", Run: tieClassesToTheirTemplateDay},
	{Name: "2026_12_08_110000_add_customized_classes_and_planning_publication", Run: addCustomizedClassesAndPlanningPublication},
	{Name: "2026_12_08_120000_tighten_payments_and_indexes", Run: tightenPaymentsAndIndexes},
	{Name: "2026_12_08_130000_add_class_moved_notification", Run: addClassMovedNotification},
	{Name: "2026_12_08_140000_make_payments_provider_agnostic", Run: makePaymentsProviderAgnostic},
	{Name: "2026_12_08_150000_add_billing_anchor", Run: addBillingAnchor},
	{Name: "2026_12_08_160000_manage_shop_catalogue", Run: manageShopCatalogue},
	{Name: "2026_12_08_170000_add_offer_versions", Run: addOfferVersions},
	{Name: "2026_12_08_182000_snapshot_sale_item_costs", Run: snapshotSaleItemCosts},
	{Name: "2026_12_08_184000_add_feed_post_notified_at", Run: addFeedPostNotifiedAt},
	{Name: "2026_12_08_190000_add_feed_post_audience", Run: addFeedPostAudience},
	{Name: "2026_12_08_192000_add_subscription_registration_fee", Run: addSubscriptionRegistrationFee},
	{Name: "2026_12_09_100000_add_performance_tracking", Run: addPerformanceTracking},
	{Name: "2026_12_09_200000_add_self_checkin", Run: addSelfCheckin},
	{Name: "2026_12_09_300000_add_box_colors", Run: addBoxColors},
	{Name: "2026_12_10_100000_scope_workouts_to_a_class_type_or_a_class", Run: scopeWorkoutsToAClassTypeOrAClass},
	{Name: "2026_12_10_200000_create_media_tables", Run: createMediaTables},
}
