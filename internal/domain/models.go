package domain

import "time"

type SubscriptionTier string

const (
	TierFree  SubscriptionTier = "FREE"
	TierStart SubscriptionTier = "START"
	TierPro   SubscriptionTier = "PRO"
)

type PhoneCondition string

const (
	ConditionNew  PhoneCondition = "NEW"
	ConditionUsed PhoneCondition = "USED"
)

type ListingStatus string

const (
	ListingActive  ListingStatus = "ACTIVE"
	ListingSold    ListingStatus = "SOLD"
	ListingHidden  ListingStatus = "HIDDEN"
	ListingDeleted ListingStatus = "DELETED"
)

type PaymentProvider string

const (
	ProviderPayme PaymentProvider = "PAYME"
	ProviderClick PaymentProvider = "CLICK"
)

type PaymentPurpose string

const (
	PurposeSubStart PaymentPurpose = "SUBSCRIPTION_START"
	PurposeSubPro   PaymentPurpose = "SUBSCRIPTION_PRO"
	PurposeVIPBoost PaymentPurpose = "VIP_BOOST"
)

type PaymentStatus string

const (
	PaymentPending    PaymentStatus = "PENDING"
	PaymentProcessing PaymentStatus = "PROCESSING"
	PaymentCompleted  PaymentStatus = "COMPLETED"
	PaymentCancelled  PaymentStatus = "CANCELLED"
	PaymentFailed     PaymentStatus = "FAILED"
)

type Mall struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	City      string    `json:"city"`
	Address   string    `json:"address"`
	Timezone  string    `json:"timezone"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type User struct {
	ID           int64     `json:"id"`
	TelegramID   int64     `json:"telegram_id"`
	Username     string    `json:"username"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	PhoneNumber  string    `json:"phone_number"`
	LanguageCode string    `json:"language_code"`
	IsBanned     bool      `json:"is_banned"`
	CreatedAt    time.Time `json:"created_at"`
}

type Shop struct {
	ID                    int64            `json:"id"`
	MallID                int64            `json:"mall_id"`
	OwnerUserID           int64            `json:"owner_user_id"`
	ShopName              string           `json:"shop_name"`
	Floor                 string           `json:"floor"`
	ShopNumber            string           `json:"shop_number"`
	PhoneNumber           string           `json:"phone_number"`
	TelegramChannelID     *int64           `json:"telegram_channel_id"`
	TelegramChannelTitle  string           `json:"telegram_channel_title"`
	SubscriptionTier      SubscriptionTier `json:"subscription_tier"`
	SubscriptionExpiresAt *time.Time       `json:"subscription_expires_at"`
	IsVerified            bool             `json:"is_verified"`
	RatingAvg             float64          `json:"rating_avg"`
	RatingCount           int              `json:"rating_count"`
	FreeListingLimit      int              `json:"free_listing_limit"`
	LogoURL               string           `json:"logo_url,omitempty"`
	CoverURL              string           `json:"cover_url,omitempty"`
	Description           string           `json:"description,omitempty"`
	WorkingHours          string           `json:"working_hours,omitempty"`
	MapURL                string           `json:"map_url,omitempty"`
	IsBlocked             bool             `json:"is_blocked,omitempty"`
	IsFeatured            bool             `json:"is_featured,omitempty"`
	MallName              string           `json:"mall_name,omitempty"`
	MallSlug              string           `json:"mall_slug,omitempty"`
	ActiveListings        int              `json:"active_listings,omitempty"`
	CreatedAt             time.Time        `json:"created_at"`
}

type Phone struct {
	ID               int64          `json:"id"`
	ShopID           int64          `json:"shop_id"`
	MallID           int64          `json:"mall_id"`
	SourceChannelID  *int64         `json:"source_channel_id,omitempty"`
	SourceMessageID  *int64         `json:"source_message_id,omitempty"`
	RawText          string         `json:"raw_text"`
	Brand            string         `json:"brand"`
	Model            string         `json:"model"`
	ModelCanonical   string         `json:"model_canonical"`
	StorageGB        *int           `json:"storage_gb,omitempty"`
	RAMGB            *int           `json:"ram_gb,omitempty"`
	Condition        PhoneCondition `json:"condition"`
	BatteryHealth    *int           `json:"battery_health,omitempty"`
	HasBoxDocs       bool           `json:"has_box_docs"`
	IMEIRegistered   *bool          `json:"imei_registered,omitempty"`
	WarrantyInfo     string         `json:"warranty_info,omitempty"`
	Color            string         `json:"color,omitempty"`
	PriceUSD         *float64       `json:"price_usd,omitempty"`
	PriceUZS         *float64       `json:"price_uzs,omitempty"`
	ExchangeRateUsed *float64       `json:"exchange_rate_used,omitempty"`
	Status           ListingStatus  `json:"status"`
	VIPUntil         *time.Time     `json:"vip_until,omitempty"`
	IsVIP            bool           `json:"is_vip"`
	ImageFileIDs     []string       `json:"image_file_ids"`
	ImageURL         string         `json:"image_url,omitempty"`
	ViewCount        int            `json:"view_count"`
	PostedAt         time.Time      `json:"posted_at"`
	SoldAt           *time.Time     `json:"sold_at,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	// joined fields
	ShopName         string `json:"shop_name,omitempty"`
	ShopNumber       string `json:"shop_number,omitempty"`
	Floor            string `json:"floor,omitempty"`
	MallName         string `json:"mall_name,omitempty"`
	MallSlug         string `json:"mall_slug,omitempty"`
	ShopPhone        string `json:"shop_phone,omitempty"`
	OwnerTgID        int64  `json:"owner_tg_id,omitempty"`
	OwnerTgUser      string `json:"owner_tg_username,omitempty"`
	ShopLogoURL      string `json:"shop_logo_url,omitempty"`
	ShopMapURL       string `json:"shop_map_url,omitempty"`
	ShopDescription  string `json:"shop_description,omitempty"`
	ShopWorkingHours string `json:"shop_working_hours,omitempty"`
}

type BuyerRequest struct {
	ID          int64           `json:"id"`
	BuyerUserID int64           `json:"buyer_user_id"`
	MallID      *int64          `json:"mall_id,omitempty"`
	Brand       string          `json:"brand"`
	Model       string          `json:"model"`
	StorageGB   *int            `json:"storage_gb,omitempty"`
	Condition   *PhoneCondition `json:"condition,omitempty"`
	MinBattery  *int            `json:"min_battery,omitempty"`
	MaxPriceUZS *float64        `json:"max_price_uzs,omitempty"`
	BudgetText  string          `json:"budget_text"`
	Notes       string          `json:"notes"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
}

type Payment struct {
	ID             int64           `json:"id"`
	Provider       PaymentProvider `json:"provider"`
	ProviderTxID   string          `json:"provider_tx_id"`
	IdempotencyKey string          `json:"idempotency_key"`
	ShopID         int64           `json:"shop_id"`
	UserID         int64           `json:"user_id"`
	Purpose        PaymentPurpose  `json:"purpose"`
	PhoneID        *int64          `json:"phone_id,omitempty"`
	AmountTiyin    int64           `json:"amount_tiyin"`
	Status         PaymentStatus   `json:"status"`
	CreatedAt      time.Time       `json:"created_at"`
}

// SearchFilter is the Mini App search query.
type SearchFilter struct {
	Query      string
	MallSlug   string
	Brand      string
	Model      string
	StorageGB  int
	Condition  string
	MinPrice   float64
	MaxPrice   float64
	MinBattery int
	Sort       string // cheapest, newest, vip
	Limit      int
	Offset     int
}

type Stats struct {
	ActiveShops       int     `json:"active_shops"`
	ActivePhones      int     `json:"active_phones"`
	DailySearches     int     `json:"daily_searches"`
	DailyRevenueUZS   float64 `json:"daily_revenue_uzs"`
	TopSearchedModels []struct {
		Model string `json:"model"`
		Count int    `json:"count"`
	} `json:"top_searched_models"`
}
