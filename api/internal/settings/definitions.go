package settings

import "slices"

// TimeZoneKey decides which calendar day it is for a tenant.
const TimeZoneKey = "locale.time_zone"

var (
	atCompany = []Level{Tenant, Company}
	atProduct = []Level{Tenant, Company, Product}
	atSelling = []Level{Tenant, Route, Staff}
	atStaff   = []Level{Tenant, Staff}
	atTenant  = []Level{Tenant}
)

func flag(key string, on bool, levels []Level) Definition {
	value := "false"
	if on {
		value = "true"
	}
	return Definition{Key: key, Kind: Bool, Default: value, Levels: levels}
}

func percent(key, value string, levels []Level) Definition {
	return Definition{Key: key, Kind: Decimal, Default: value, Max: 100, Levels: levels}
}

func choice(key string, levels []Level, def string, others ...string) Definition {
	return Definition{Key: key, Kind: Choice, Default: def, Options: append([]string{def}, others...), Levels: levels}
}

func whole(key, value string, lowest, highest int64) Definition {
	return Definition{Key: key, Kind: Int, Default: value, Min: lowest, Max: highest, Levels: atTenant}
}

var definitions = []Definition{
	choice("pricing.method", atCompany, "trade_price", "markup", "commission_off"),
	percent("pricing.company_discount_percent", "0", atProduct),
	percent("pricing.markup_percent", "0", atProduct),
	percent("pricing.commission_percent", "0", atProduct),
	percent("pricing.vat_percent", "0", atProduct),
	percent("pricing.collected_tax_percent", "0", atProduct),
	{Key: "pricing.shop_price_decimals", Kind: Int, Default: "2", Max: 4, Levels: atCompany},
	choice("pricing.delivery_price", atCompany, "order", "delivery"),

	flag("credit.allowed", true, atSelling),
	// Zero means no limit.
	{Key: "credit.limit_taka", Kind: Decimal, Default: "0", Max: 1_000_000_000, Levels: atSelling},
	choice("cash.shortage", atStaff, "salary_deduction", "record_only"),

	flag("delivery.next_day", true, atTenant),
	flag("delivery.same_day", true, atTenant),
	flag("delivery.spot_sale", true, atTenant),
	flag("stock.batch_tracking", false, atProduct),

	flag("payroll.commission", false, atStaff),
	flag("payroll.target_bonus", false, atStaff),
	percent("payroll.festival_bonus_percent", "50", atStaff),
	whole("payroll.festival_bonuses_per_year", "2", 0, 12),
	flag("payroll.provident_fund", false, atStaff),
	percent("payroll.provident_fund_staff_percent", "0", atStaff),
	percent("payroll.provident_fund_company_percent", "0", atStaff),
	whole("payroll.provident_fund_vesting_years", "3", 0, 50),

	flag("invoice.vat", false, atCompany),
	choice("invoice.paper", atTenant, "a4", "a5", "half_a4"),
	choice("invoice.language", atTenant, "both", "bn", "en"),
	whole("calendar.fiscal_year_start_month", "7", 1, 12),
	choice("calendar.weekend", atTenant, "friday", "saturday", "sunday", "monday", "tuesday", "wednesday", "thursday"),
	{Key: TimeZoneKey, Kind: TimeZone, Default: "Asia/Dhaka", Levels: atTenant},
}

// Definitions returns every setting.
func Definitions() []Definition { return slices.Clone(definitions) }

// Lookup finds a setting by key.
func Lookup(key string) (Definition, bool) {
	i := slices.IndexFunc(definitions, func(d Definition) bool { return d.Key == key })
	if i < 0 {
		return Definition{}, false
	}
	return definitions[i], true
}
