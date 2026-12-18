// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.
package anyapi

// generatedNamespaces attaches every platform namespace to a Client.
type generatedNamespaces struct {
	Ahrefs            *AhrefsNamespace
	Airbnb            *AirbnbNamespace
	Alibaba           *AlibabaNamespace
	Alibaba1688       *Alibaba1688Namespace
	Aliexpress        *AliexpressNamespace
	Amazon            *AmazonNamespace
	Appstore          *AppstoreNamespace
	Asos              *AsosNamespace
	Baidu             *BaiduNamespace
	Bestbuy           *BestbuyNamespace
	Bilibili          *BilibiliNamespace
	Bing              *BingNamespace
	Bluesky           *BlueskyNamespace
	Booking           *BookingNamespace
	Brave             *BraveNamespace
	Capterra          *CapterraNamespace
	Cards             *CardsNamespace
	Chatgpt           *ChatgptNamespace
	Coinmarketcap     *CoinmarketcapNamespace
	CompanyEnrichment *CompanyEnrichmentNamespace
	CompanyIdentify   *CompanyIdentifyNamespace
	CompanySearch     *CompanySearchNamespace
	Congress          *CongressNamespace
	ContactEnrichment *ContactEnrichmentNamespace
	Douyin            *DouyinNamespace
	Duckduckgo        *DuckduckgoNamespace
	Ebay              *EbayNamespace
	Email             *EmailNamespace
	EmailFinding      *EmailFindingNamespace
	EmailVerification *EmailVerificationNamespace
	Etsy              *EtsyNamespace
	Facebook          *FacebookNamespace
	Fiverr            *FiverrNamespace
	G2                *G2Namespace
	Gemini            *GeminiNamespace
	Github            *GithubNamespace
	Glassdoor         *GlassdoorNamespace
	Google            *GoogleNamespace
	GoogleAds         *GoogleAdsNamespace
	GoogleFinance     *GoogleFinanceNamespace
	GoogleFlights     *GoogleFlightsNamespace
	GoogleHotels      *GoogleHotelsNamespace
	GoogleShopping    *GoogleShoppingNamespace
	Hackernews        *HackernewsNamespace
	Ikea              *IkeaNamespace
	Indeed            *IndeedNamespace
	Instagram         *InstagramNamespace
	JobSearch         *JobSearchNamespace
	Levels            *LevelsNamespace
	Linkedin          *LinkedinNamespace
	Linktree          *LinktreeNamespace
	Maps              *MapsNamespace
	Mercari           *MercariNamespace
	MobilePhone       *MobilePhoneNamespace
	Naver             *NaverNamespace
	Nextdoor          *NextdoorNamespace
	PeopleSearch      *PeopleSearchNamespace
	Perplexity        *PerplexityNamespace
	Person            *PersonNamespace
	PersonEnrichment  *PersonEnrichmentNamespace
	Pexels            *PexelsNamespace
	Pinterest         *PinterestNamespace
	Playstore         *PlaystoreNamespace
	Polymarket        *PolymarketNamespace
	PropertyRecords   *PropertyRecordsNamespace
	Realtor           *RealtorNamespace
	Reddit            *RedditNamespace
	Redfin            *RedfinNamespace
	Rednote           *RednoteNamespace
	SEO               *SEONamespace
	Samsclub          *SamsclubNamespace
	Sec               *SecNamespace
	Semrush           *SemrushNamespace
	Shein             *SheinNamespace
	Shopify           *ShopifyNamespace
	Similarweb        *SimilarwebNamespace
	Slickdeals        *SlickdealsNamespace
	Snapchat          *SnapchatNamespace
	Social            *SocialNamespace
	Spotify           *SpotifyNamespace
	Substack          *SubstackNamespace
	Target            *TargetNamespace
	Technographics    *TechnographicsNamespace
	Telegram          *TelegramNamespace
	Temu              *TemuNamespace
	Threads           *ThreadsNamespace
	Tiktok            *TiktokNamespace
	TiktokShop        *TiktokShopNamespace
	Tripadvisor       *TripadvisorNamespace
	Trustpilot        *TrustpilotNamespace
	Truthsocial       *TruthsocialNamespace
	Twitch            *TwitchNamespace
	Twitter           *TwitterNamespace
	Unsplash          *UnsplashNamespace
	Upwork            *UpworkNamespace
	Vrbo              *VrboNamespace
	Walmart           *WalmartNamespace
	Web               *WebNamespace
	Wechat            *WechatNamespace
	Weibo             *WeiboNamespace
	Workday           *WorkdayNamespace
	YahooFinance      *YahooFinanceNamespace
	Yandex            *YandexNamespace
	Yelp              *YelpNamespace
	Youtube           *YoutubeNamespace
	Zhihu             *ZhihuNamespace
	Zillow            *ZillowNamespace
}

func newGeneratedNamespaces(c *Client) generatedNamespaces {
	return generatedNamespaces{
		Ahrefs:            &AhrefsNamespace{client: c},
		Airbnb:            &AirbnbNamespace{client: c},
		Alibaba:           &AlibabaNamespace{client: c},
		Alibaba1688:       &Alibaba1688Namespace{client: c},
		Aliexpress:        &AliexpressNamespace{client: c},
		Amazon:            &AmazonNamespace{client: c},
		Appstore:          &AppstoreNamespace{client: c},
		Asos:              &AsosNamespace{client: c},
		Baidu:             &BaiduNamespace{client: c},
		Bestbuy:           &BestbuyNamespace{client: c},
		Bilibili:          &BilibiliNamespace{client: c},
		Bing:              &BingNamespace{client: c},
		Bluesky:           &BlueskyNamespace{client: c},
		Booking:           &BookingNamespace{client: c},
		Brave:             &BraveNamespace{client: c},
		Capterra:          &CapterraNamespace{client: c},
		Cards:             &CardsNamespace{client: c},
		Chatgpt:           &ChatgptNamespace{client: c},
		Coinmarketcap:     &CoinmarketcapNamespace{client: c},
		CompanyEnrichment: &CompanyEnrichmentNamespace{client: c},
		CompanyIdentify:   &CompanyIdentifyNamespace{client: c},
		CompanySearch:     &CompanySearchNamespace{client: c},
		Congress:          &CongressNamespace{client: c},
		ContactEnrichment: &ContactEnrichmentNamespace{client: c},
		Douyin:            &DouyinNamespace{client: c},
		Duckduckgo:        &DuckduckgoNamespace{client: c},
		Ebay:              &EbayNamespace{client: c},
		Email:             &EmailNamespace{client: c},
		EmailFinding:      &EmailFindingNamespace{client: c},
		EmailVerification: &EmailVerificationNamespace{client: c},
		Etsy:              &EtsyNamespace{client: c},
		Facebook:          &FacebookNamespace{client: c},
		Fiverr:            &FiverrNamespace{client: c},
		G2:                &G2Namespace{client: c},
		Gemini:            &GeminiNamespace{client: c},
		Github:            &GithubNamespace{client: c},
		Glassdoor:         &GlassdoorNamespace{client: c},
		Google:            &GoogleNamespace{client: c},
		GoogleAds:         &GoogleAdsNamespace{client: c},
		GoogleFinance:     &GoogleFinanceNamespace{client: c},
		GoogleFlights:     &GoogleFlightsNamespace{client: c},
		GoogleHotels:      &GoogleHotelsNamespace{client: c},
		GoogleShopping:    &GoogleShoppingNamespace{client: c},
		Hackernews:        &HackernewsNamespace{client: c},
		Ikea:              &IkeaNamespace{client: c},
		Indeed:            &IndeedNamespace{client: c},
		Instagram:         &InstagramNamespace{client: c},
		JobSearch:         &JobSearchNamespace{client: c},
		Levels:            &LevelsNamespace{client: c},
		Linkedin:          &LinkedinNamespace{client: c},
		Linktree:          &LinktreeNamespace{client: c},
		Maps:              &MapsNamespace{client: c},
		Mercari:           &MercariNamespace{client: c},
		MobilePhone:       &MobilePhoneNamespace{client: c},
		Naver:             &NaverNamespace{client: c},
		Nextdoor:          &NextdoorNamespace{client: c},
		PeopleSearch:      &PeopleSearchNamespace{client: c},
		Perplexity:        &PerplexityNamespace{client: c},
		Person:            &PersonNamespace{client: c},
		PersonEnrichment:  &PersonEnrichmentNamespace{client: c},
		Pexels:            &PexelsNamespace{client: c},
		Pinterest:         &PinterestNamespace{client: c},
		Playstore:         &PlaystoreNamespace{client: c},
		Polymarket:        &PolymarketNamespace{client: c},
		PropertyRecords:   &PropertyRecordsNamespace{client: c},
		Realtor:           &RealtorNamespace{client: c},
		Reddit:            &RedditNamespace{client: c},
		Redfin:            &RedfinNamespace{client: c},
		Rednote:           &RednoteNamespace{client: c},
		SEO:               &SEONamespace{client: c},
		Samsclub:          &SamsclubNamespace{client: c},
		Sec:               &SecNamespace{client: c},
		Semrush:           &SemrushNamespace{client: c},
		Shein:             &SheinNamespace{client: c},
		Shopify:           &ShopifyNamespace{client: c},
		Similarweb:        &SimilarwebNamespace{client: c},
		Slickdeals:        &SlickdealsNamespace{client: c},
		Snapchat:          &SnapchatNamespace{client: c},
		Social:            &SocialNamespace{client: c},
		Spotify:           &SpotifyNamespace{client: c},
		Substack:          &SubstackNamespace{client: c},
		Target:            &TargetNamespace{client: c},
		Technographics:    &TechnographicsNamespace{client: c},
		Telegram:          &TelegramNamespace{client: c},
		Temu:              &TemuNamespace{client: c},
		Threads:           &ThreadsNamespace{client: c},
		Tiktok:            &TiktokNamespace{client: c},
		TiktokShop:        &TiktokShopNamespace{client: c},
		Tripadvisor:       &TripadvisorNamespace{client: c},
		Trustpilot:        &TrustpilotNamespace{client: c},
		Truthsocial:       &TruthsocialNamespace{client: c},
		Twitch:            &TwitchNamespace{client: c},
		Twitter:           &TwitterNamespace{client: c},
		Unsplash:          &UnsplashNamespace{client: c},
		Upwork:            &UpworkNamespace{client: c},
		Vrbo:              &VrboNamespace{client: c},
		Walmart:           &WalmartNamespace{client: c},
		Web:               &WebNamespace{client: c},
		Wechat:            &WechatNamespace{client: c},
		Weibo:             &WeiboNamespace{client: c},
		Workday:           &WorkdayNamespace{client: c},
		YahooFinance:      &YahooFinanceNamespace{client: c},
		Yandex:            &YandexNamespace{client: c},
		Yelp:              &YelpNamespace{client: c},
		Youtube:           &YoutubeNamespace{client: c},
		Zhihu:             &ZhihuNamespace{client: c},
		Zillow:            &ZillowNamespace{client: c},
	}
}
