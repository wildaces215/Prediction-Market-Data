package main

import "time"

type MarketsList struct {
	Markets []struct {
		Ticker                  string    `json:"ticker"`
		EventTicker             string    `json:"event_ticker"`
		MarketType              string    `json:"market_type"`
		Title                   string    `json:"title"`
		Subtitle                string    `json:"subtitle"`
		YesSubTitle             string    `json:"yes_sub_title"`
		NoSubTitle              string    `json:"no_sub_title"`
		OpenTime                time.Time `json:"open_time"`
		CloseTime               time.Time `json:"close_time"`
		ExpectedExpirationTime  time.Time `json:"expected_expiration_time"`
		ExpirationTime          time.Time `json:"expiration_time"`
		LatestExpirationTime    time.Time `json:"latest_expiration_time"`
		SettlementTimerSeconds  int       `json:"settlement_timer_seconds"`
		Status                  string    `json:"status"`
		ResponsePriceUnits      string    `json:"response_price_units"`
		YesBid                  int       `json:"yes_bid"`
		YesBidDollars           string    `json:"yes_bid_dollars"`
		YesAsk                  int       `json:"yes_ask"`
		YesAskDollars           string    `json:"yes_ask_dollars"`
		NoBid                   int       `json:"no_bid"`
		NoBidDollars            string    `json:"no_bid_dollars"`
		NoAsk                   int       `json:"no_ask"`
		NoAskDollars            string    `json:"no_ask_dollars"`
		LastPrice               int       `json:"last_price"`
		LastPriceDollars        string    `json:"last_price_dollars"`
		Volume                  int       `json:"volume"`
		Volume24H               int       `json:"volume_24h"`
		Result                  string    `json:"result"`
		CanCloseEarly           bool      `json:"can_close_early"`
		OpenInterest            int       `json:"open_interest"`
		NotionalValue           int       `json:"notional_value"`
		NotionalValueDollars    string    `json:"notional_value_dollars"`
		PreviousYesBid          int       `json:"previous_yes_bid"`
		PreviousYesBidDollars   string    `json:"previous_yes_bid_dollars"`
		PreviousYesAsk          int       `json:"previous_yes_ask"`
		PreviousYesAskDollars   string    `json:"previous_yes_ask_dollars"`
		PreviousPrice           int       `json:"previous_price"`
		PreviousPriceDollars    string    `json:"previous_price_dollars"`
		Liquidity               int       `json:"liquidity"`
		LiquidityDollars        string    `json:"liquidity_dollars"`
		SettlementValue         int       `json:"settlement_value"`
		SettlementValueDollars  string    `json:"settlement_value_dollars"`
		ExpirationValue         string    `json:"expiration_value"`
		Category                string    `json:"category"`
		RiskLimitCents          int       `json:"risk_limit_cents"`
		FeeWaiverExpirationTime time.Time `json:"fee_waiver_expiration_time"`
		EarlyCloseCondition     string    `json:"early_close_condition"`
		TickSize                int       `json:"tick_size"`
		StrikeType              string    `json:"strike_type"`
		FloorStrike             int       `json:"floor_strike"`
		CapStrike               int       `json:"cap_strike"`
		FunctionalStrike        string    `json:"functional_strike"`
		CustomStrike            struct {
		} `json:"custom_strike"`
		RulesPrimary        string `json:"rules_primary"`
		RulesSecondary      string `json:"rules_secondary"`
		MveCollectionTicker string `json:"mve_collection_ticker"`
		MveSelectedLegs     []struct {
			EventTicker  string `json:"event_ticker"`
			MarketTicker string `json:"market_ticker"`
			Side         string `json:"side"`
		} `json:"mve_selected_legs"`
		PrimaryParticipantKey string `json:"primary_participant_key"`
		PriceLevelStructure   string `json:"price_level_structure"`
		PriceRanges           []struct {
			Start string `json:"start"`
			End   string `json:"end"`
			Step  string `json:"step"`
		} `json:"price_ranges"`
	} `json:"markets"`
	Cursor string `json:"cursor"`
}

type GetSeriesList struct {
	Series []struct {
		AdditionalProhibitions interface{} `json:"additional_prohibitions"`
		Category               string      `json:"category"`
		ContractTermsURL       string      `json:"contract_terms_url"`
		ContractURL            string      `json:"contract_url"`
		FeeMultiplier          int         `json:"fee_multiplier"`
		FeeType                string      `json:"fee_type"`
		Frequency              string      `json:"frequency"`
		SettlementSources      []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"settlement_sources"`
		Tags   []string `json:"tags"`
		Ticker string   `json:"ticker"`
		Title  string   `json:"title"`
	} `json:"series"`
}
