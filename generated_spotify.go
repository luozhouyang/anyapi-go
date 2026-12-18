// Code generated from getanyapi-com/sdks openapi.json and catalog.json; DO NOT EDIT.
// Source digest: sha256:0dcc50b8d6e54013.
// Source revision: f727ec6.

package anyapi

import "context"

// SpotifyAlbumInput is the request body for Spotify Album (spotify.album).
type SpotifyAlbumInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Spotify album ID (alternative to url).
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Spotify album URL (e.g. https://open.spotify.com/album/0pgrg7phBbnwGJ2HBEl9EG). A /album/ link with no album id after it names no album and is refused as invalid input, with no charge, as is the bare Spotify home link.
	URL *string `json:"url,omitempty"`
}

// SpotifyAlbumData is the data payload for Spotify Album (spotify.album).
type SpotifyAlbumData struct {
	// ArtistName: Name of the primary artist.
	ArtistName *string `json:"artistName,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	// Label: Populated whenever the provider has data for the entity.
	Label string `json:"label"`
	// Name: Populated whenever the provider has data for the entity.
	Name       string `json:"name"`
	Popularity int64  `json:"popularity"`
	// ReleaseDate: Populated whenever the provider has data for the entity.
	ReleaseDate string `json:"releaseDate"`
	// Tracks: Populated whenever the provider has data for the entity.
	Tracks []SpotifyAlbumTrack `json:"tracks"`
	// Type: Populated whenever the provider has data for the entity.
	Type string `json:"type"`
	// URI: Populated whenever the provider has data for the entity.
	URI string `json:"uri"`
	// URL: Canonical Spotify web URL, tracking query parameters stripped.
	URL *string `json:"url,omitempty"`
}

// SpotifyAlbumTrack is a generated object type.
type SpotifyAlbumTrack struct {
	// ArtistName: Name of the primary artist.
	ArtistName *string `json:"artistName,omitempty"`
	DurationMs int64   `json:"durationMs"`
	Name       string  `json:"name"`
	Playcount  int64   `json:"playcount"`
	// TrackNumber: Position of the track within the album.
	TrackNumber *int64 `json:"trackNumber,omitempty"`
	URI         string `json:"uri"`
}

// SpotifyArtistInput is the request body for Spotify Artist (spotify.artist).
type SpotifyArtistInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Spotify artist ID (alternative to url).
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `popularity`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on an artist that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Spotify artist URL (e.g. https://open.spotify.com/artist/3DiDSECUqqY1AuBP8qtaIa). A /artist/ link with no artist id after it names no artist and is refused as invalid input, with no charge, as is the bare Spotify home link.
	URL *string `json:"url,omitempty"`
}

// SpotifyArtistData is the data payload for Spotify Artist (spotify.artist).
type SpotifyArtistData struct {
	// Albums: Populated whenever the provider has data for the entity.
	Albums []SpotifyArtistAlbum `json:"albums"`
	// Bio: Artist biography text.
	Bio *string `json:"bio,omitempty"`
	// Followers: Number of Spotify followers the artist has.
	Followers *int64 `json:"followers,omitempty"`
	// ID: Spotify artist ID.
	ID *string `json:"id,omitempty"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	// Name: Artist display name.
	Name *string `json:"name,omitempty"`
	// Popularity: Spotify popularity score for the artist, 0 to 100.
	Popularity *int64 `json:"popularity,omitempty"`
	// TopTracks: Populated whenever the provider has data for the entity.
	TopTracks []SpotifyArtistTopTrack `json:"topTracks"`
	// URL: Canonical Spotify web URL, tracking query parameters stripped.
	URL *string `json:"url,omitempty"`
	// Verified: Whether the artist profile is verified on Spotify.
	Verified *bool `json:"verified,omitempty"`
}

// SpotifyArtistAlbum is a generated object type.
type SpotifyArtistAlbum struct {
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	// Label: Record label that released the album.
	Label *string `json:"label,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name       string `json:"name"`
	TrackCount int64  `json:"trackCount"`
	// Type: Populated whenever the provider has data for the entity.
	Type string `json:"type"`
	// URI: Populated whenever the provider has data for the entity.
	URI string `json:"uri"`
	// URL: Canonical Spotify web URL, tracking query parameters stripped.
	URL *string `json:"url,omitempty"`
	// Year: Populated whenever the provider has data for the entity.
	Year int64 `json:"year"`
}

// SpotifyArtistTopTrack is a generated object type.
type SpotifyArtistTopTrack struct {
	// ArtistName: Name of the primary artist.
	ArtistName *string `json:"artistName,omitempty"`
	// DurationMs: Length of the track in milliseconds.
	DurationMs *int64 `json:"durationMs,omitempty"`
	ID         string `json:"id"`
	// Image: URL of the cover art image.
	Image     *string `json:"image,omitempty"`
	Name      string  `json:"name"`
	Playcount int64   `json:"playcount"`
	// Popularity: Spotify popularity score for the track, 0 to 100.
	Popularity *int64 `json:"popularity,omitempty"`
	URI        string `json:"uri"`
}

// SpotifyPlayCountInput is the request body for Spotify Play Count (spotify.play_count).
type SpotifyPlayCountInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// RequireFields: Optional; omit it and routing is unchanged, with the cheapest source serving. Name the output fields this request must be able to return, for example `albumName` or `image`, and it is served only by a source that returns every one of them. Fields you do not name are still returned whenever the serving source has them. This can raise your price: when the cheapest source cannot return a named field, a dearer source serves, and you are quoted and charged its price. A named field can still be absent on a track that genuinely lacks it. Naming a combination that no single source returns together is refused as invalid input, with no charge.
	RequireFields []string `json:"requireFields,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Spotify track, album, or artist URL to fetch stream counts for (e.g. https://open.spotify.com/track/3n3Ppam7vgaVa1iaRUc9Lp).
	URL string `json:"url"`
}

// SpotifyPlayCountData is the data payload for Spotify Play Count (spotify.play_count).
type SpotifyPlayCountData struct {
	// Items: Play-count records for the requested Spotify entity (one per track). Populated whenever the provider has data for the entity.
	Items []SpotifyPlayCountItem `json:"items"`
}

// SpotifyPlayCountItem is a generated object type.
type SpotifyPlayCountItem struct {
	// AlbumName: Name of the album the track belongs to. Empty when the upstream omits it.
	AlbumName *string `json:"albumName,omitempty"`
	// ArtistName: Name of the primary artist. Empty when the upstream omits it.
	ArtistName *string `json:"artistName,omitempty"`
	// DurationMs: Track duration in milliseconds.
	DurationMs *int64 `json:"durationMs,omitempty"`
	// ID: The Spotify entity ID. Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	// Name: The track (or entity) name. Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// PlayCount: Total number of streams/plays for the track. Populated whenever the provider has data for the entity.
	PlayCount int64 `json:"playCount"`
	// PreviewURL: URL of the 30-second audio preview.
	PreviewURL *string `json:"previewUrl,omitempty"`
	// ReleaseDate: Release date as an ISO 8601 string.
	ReleaseDate *string `json:"releaseDate,omitempty"`
	// TrackNumber: Position of the track within its album.
	TrackNumber *int64 `json:"trackNumber,omitempty"`
	// Type: The Spotify entity type (e.g. "track").
	Type *string `json:"type,omitempty"`
	// URL: Canonical open.spotify.com URL for the entity, with tracking query params stripped. Populated whenever the provider has data for the entity.
	URL string `json:"url"`
}

// SpotifyPodcastInput is the request body for Spotify Podcast (spotify.podcast).
type SpotifyPodcastInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Spotify podcast show ID (alternative to url).
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Spotify podcast show URL (e.g. https://open.spotify.com/show/3mliji9352UAk3XnWElnDV). A /show/ link with no show id after it names no show and is refused as invalid input, with no charge, as is the bare Spotify home link.
	URL *string `json:"url,omitempty"`
}

// SpotifyPodcastData is the data payload for Spotify Podcast (spotify.podcast).
type SpotifyPodcastData struct {
	AverageRating float64 `json:"averageRating"`
	// Description: Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// Publisher: Populated whenever the provider has data for the entity.
	Publisher    string `json:"publisher"`
	TotalRatings int64  `json:"totalRatings"`
	// URI: Populated whenever the provider has data for the entity.
	URI string `json:"uri"`
	// URL: Canonical Spotify web URL, tracking query parameters stripped.
	URL *string `json:"url,omitempty"`
}

// SpotifyPodcastEpisodesInput is the request body for Spotify Podcast Episodes (spotify.podcast_episodes).
type SpotifyPodcastEpisodesInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// Cursor: Pagination cursor from a previous response for subsequent pages.
	Cursor *string `json:"cursor,omitempty"`
	// ID: Spotify podcast show ID (alternative to url).
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// Pages: Omit for one page at the standard per-page price with nextCursor when available. Send pages: 1 for one final page without nextCursor. This unlocks first-page-only sources, full failover, more capacity and any lower single-page price. Send pages: 2 through 10 with a wallet balance to fetch up to that many pages in one final call without nextCursor. The call stops when results end. You pay only for billable pages returned, at the applicable per-page price including any multi-page discount.
	Pages *int64 `json:"pages,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Spotify podcast show URL (e.g. https://open.spotify.com/show/4rOoJ6Egrf8K2IrywzwOMk). A /show/ link with no show id after it names no show and is refused as invalid input, with no charge, as is the bare Spotify home link.
	URL *string `json:"url,omitempty"`
}

// SpotifyPodcastEpisodesData is the data payload for Spotify Podcast Episodes (spotify.podcast_episodes).
type SpotifyPodcastEpisodesData struct {
	// Episodes: Populated whenever the provider has data for the entity.
	Episodes []SpotifyPodcastEpisodesEpisode `json:"episodes"`
	// NextCursor: Opaque cursor for the next page of episodes, or null when this lane has no more. Pass it back as cursor to continue.
	NextCursor *string `json:"nextCursor"`
	TotalCount int64   `json:"totalCount"`
}

// SpotifyPodcastEpisodesEpisode is a generated object type.
type SpotifyPodcastEpisodesEpisode struct {
	// Description: Populated whenever the provider has data for the entity.
	Description string `json:"description"`
	DurationMs  int64  `json:"durationMs"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// ReleaseDate: Populated whenever the provider has data for the entity.
	ReleaseDate string `json:"releaseDate"`
	// URI: Populated whenever the provider has data for the entity.
	URI string `json:"uri"`
}

// SpotifySearchInput is the request body for Spotify Search (spotify.search).
type SpotifySearchInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Query: Search term (e.g. "my first million").
	Query string `json:"query"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
}

// SpotifySearchData is the data payload for Spotify Search (spotify.search).
type SpotifySearchData struct {
	// Albums: Populated whenever the provider has data for the entity.
	Albums []SpotifySearchAlbum `json:"albums"`
	// Artists: Populated whenever the provider has data for the entity.
	Artists []SpotifySearchArtist `json:"artists"`
	// Podcasts: Populated whenever the provider has data for the entity.
	Podcasts []SpotifySearchPodcast `json:"podcasts"`
	// Tracks: Populated whenever the provider has data for the entity.
	Tracks []SpotifySearchTrack `json:"tracks"`
}

// SpotifySearchAlbum is a generated object type.
type SpotifySearchAlbum struct {
	// ArtistName: Name of the primary artist.
	ArtistName *string `json:"artistName,omitempty"`
	ID         string  `json:"id"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	Name  string  `json:"name"`
	// Type: Album type, for example ALBUM, SINGLE or COMPILATION.
	Type *string `json:"type,omitempty"`
	URI  string  `json:"uri"`
	Year int64   `json:"year"`
}

// SpotifySearchArtist is a generated object type.
type SpotifySearchArtist struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URI      string `json:"uri"`
	Verified bool   `json:"verified"`
}

// SpotifySearchPodcast is a generated object type.
type SpotifySearchPodcast struct {
	ID string `json:"id"`
	// Image: URL of the cover art image.
	Image     *string `json:"image,omitempty"`
	Name      string  `json:"name"`
	Publisher string  `json:"publisher"`
	// URI: Spotify URI of the podcast show.
	URI *string `json:"uri,omitempty"`
}

// SpotifySearchTrack is a generated object type.
type SpotifySearchTrack struct {
	// AlbumName: Name of the album the track appears on.
	AlbumName *string `json:"albumName,omitempty"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name string `json:"name"`
	// URI: Populated whenever the provider has data for the entity.
	URI string `json:"uri"`
}

// SpotifyTrackInput is the request body for Spotify Track (spotify.track).
type SpotifyTrackInput struct {
	// AllowFallbacks: Optional, default true. We recommend leaving it out. Setting it to false is experimental (its behavior may change) and ties the request to the sources listed in `source`: only they may serve, the request is refused with no charge if none of them can, and no other source rescues it when they fail. To control cost, set `max_cost_usd` instead: the REST query parameter or MCP `run_api` argument, on requests paid from your AnyAPI wallet. When true, the listed sources are tried first and any other source may serve after them, at the normal price.
	AllowFallbacks *bool `json:"allowFallbacks,omitempty"`
	// ID: Spotify track ID (alternative to url).
	ID *string `json:"id,omitempty"`
	// IgnoreSources: Optional. Source ids to skip for this request, taken from this endpoint's `lanes[].source.id`. The cheapest remaining source serves. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the remaining sources. An id that does not serve this endpoint, or that is also in `source`, is rejected as invalid input with no charge; skipping every source is rejected the same way.
	IgnoreSources []string `json:"ignoreSources,omitempty"`
	// PreferLatencyUnderMs: Optional; omit it and routing is unchanged, with the cheapest source serving. Prefer sources whose typical response time (median over the trailing 30 days, as published on this endpoint's lane health) is under this many milliseconds; among those, the cheapest serves. This can raise your price: when the cheapest source misses the target, a faster and dearer one serves, and you are quoted and charged its price. If no source is that fast the request is still served, by whichever source offers the best speed for its price - it is never refused for being slow. Sources we have not timed are tried last. This is a preference, not a guarantee: the median describes past requests and is not a ceiling on this one, and it excludes any wait this request itself asks for. On a paginated walk it applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferLatencyUnderMs *int64 `json:"preferLatencyUnderMs,omitempty"`
	// PreferQuality: Optional; omit it and routing is unchanged, with the cheapest source serving. Choose `best_value` to prefer the source with the lowest price per quality-weighted benchmark score, or `best_quality` to prefer the source with the highest published benchmark score, which may choose a dearer source even for a small score difference. This can raise your price: when a dearer source scores better, you are quoted and charged its price. Sources without a current benchmark are tried last, and the request is never refused for lacking one. Cannot be combined with `preferLatencyUnderMs`. Has no effect on an API without a benchmark, and on a paginated walk applies to the first page only: later pages stay with the source that page chose, at the price it was quoted.
	PreferQuality *string `json:"preferQuality,omitempty"`
	// Source: Optional and experimental: its behavior may change. We recommend leaving it out and letting automatic routing choose: routing serves the cheapest source, uses cheaper sources as they are added, and fails over to another source when one fails, so your requests are not tied to the uptime of one source. To control cost, set a price ceiling instead: on requests paid from your AnyAPI wallet, the `max_cost_usd` REST query parameter or MCP `run_api` argument skips any source that would charge more, and refuses the request with no charge if none is left. Avoid pinning a single source, especially with `allowFallbacks` false: when that source has an outage your requests fail while others are served. If you send it, list source ids from this endpoint's `lanes[].source.id` in /catalog or /apis; they are tried first in the order given, then the others, unless `allowFallbacks` is false. You are charged for the source that serves, plus any source tried before it that charged for its attempt, and never more than the most this endpoint can cost with the sources that may serve. An id that does not serve this endpoint is rejected as invalid input with no charge; a listed source that is not serving right now is skipped and another source serves, or, with `allowFallbacks` false, the request is refused with no charge. On a paginated walk, later pages must include the source that served page one, or omit `source`, unless no listed source is serving right now.
	Source []string `json:"source,omitempty"`
	// URL: Spotify track URL (e.g. https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT). A /track/ link with no track id after it names no track and is refused as invalid input, with no charge, as is the bare Spotify home link.
	URL *string `json:"url,omitempty"`
}

// SpotifyTrackData is the data payload for Spotify Track (spotify.track).
type SpotifyTrackData struct {
	// AlbumName: Name of the album the track appears on.
	AlbumName *string `json:"albumName,omitempty"`
	// ArtistName: Name of the primary artist.
	ArtistName *string `json:"artistName,omitempty"`
	// DurationMs: Populated whenever the provider has data for the entity.
	DurationMs int64 `json:"durationMs"`
	// ID: Populated whenever the provider has data for the entity.
	ID string `json:"id"`
	// Image: URL of the cover art image.
	Image *string `json:"image,omitempty"`
	// Name: Populated whenever the provider has data for the entity.
	Name       string `json:"name"`
	Playcount  int64  `json:"playcount"`
	Popularity int64  `json:"popularity"`
	// ReleaseDate: Album release date as an ISO 8601 string.
	ReleaseDate *string `json:"releaseDate,omitempty"`
	// ShareURL: Populated whenever the provider has data for the entity.
	ShareURL string `json:"shareUrl"`
	// TrackNumber: Populated whenever the provider has data for the entity.
	TrackNumber int64 `json:"trackNumber"`
	// URI: Populated whenever the provider has data for the entity.
	URI string `json:"uri"`
}

// SpotifyNamespace exposes typed methods for the spotify platform.
type SpotifyNamespace struct {
	client *Client
}

// Album calls Spotify Album (slug "spotify.album").
//
// Fetch a Spotify album's tracklist, play counts, label, and release details by album URL or ID.
func (n *SpotifyNamespace) Album(ctx context.Context, input SpotifyAlbumInput, opts ...RequestOption) (*RunResult[SpotifyAlbumData], error) {
	return runTyped[SpotifyAlbumData](ctx, n.client, "spotify.album", input, opts...)
}

// Artist calls Spotify Artist (slug "spotify.artist").
//
// Fetch a Spotify artist's discography (albums, singles, top tracks) and metadata by artist URL or ID.
func (n *SpotifyNamespace) Artist(ctx context.Context, input SpotifyArtistInput, opts ...RequestOption) (*RunResult[SpotifyArtistData], error) {
	return runTyped[SpotifyArtistData](ctx, n.client, "spotify.artist", input, opts...)
}

// PlayCount calls Spotify Play Count (slug "spotify.play_count").
//
// Fetch stream counts and stats for a Spotify track, album, or artist URL.
func (n *SpotifyNamespace) PlayCount(ctx context.Context, input SpotifyPlayCountInput, opts ...RequestOption) (*RunResult[SpotifyPlayCountData], error) {
	return runTyped[SpotifyPlayCountData](ctx, n.client, "spotify.play_count", input, opts...)
}

// Podcast calls Spotify Podcast (slug "spotify.podcast").
//
// Fetch a Spotify podcast show's name, publisher, description, rating, and topics by show URL or ID.
func (n *SpotifyNamespace) Podcast(ctx context.Context, input SpotifyPodcastInput, opts ...RequestOption) (*RunResult[SpotifyPodcastData], error) {
	return runTyped[SpotifyPodcastData](ctx, n.client, "spotify.podcast", input, opts...)
}

// PodcastEpisodes calls Spotify Podcast Episodes (slug "spotify.podcast_episodes").
//
// List a Spotify podcast show's episodes with titles, durations, descriptions, and release dates by show URL or ID.
func (n *SpotifyNamespace) PodcastEpisodes(ctx context.Context, input SpotifyPodcastEpisodesInput, opts ...RequestOption) (*RunResult[SpotifyPodcastEpisodesData], error) {
	return runTyped[SpotifyPodcastEpisodesData](ctx, n.client, "spotify.podcast_episodes", input, opts...)
}

// IterPodcastEpisodes iterates items across pages for Spotify Podcast Episodes (slug "spotify.podcast_episodes").
// Use Pages to walk whole result pages instead, each carrying its own CostUSD.
//
// List a Spotify podcast show's episodes with titles, durations, descriptions, and release dates by show URL or ID.
func (n *SpotifyNamespace) IterPodcastEpisodes(ctx context.Context, input SpotifyPodcastEpisodesInput, opts ...RequestOption) *Paginator[SpotifyPodcastEpisodesEpisode, SpotifyPodcastEpisodesData] {
	return newPaginator[SpotifyPodcastEpisodesEpisode, SpotifyPodcastEpisodesData](n.client, "spotify.podcast_episodes", input, "episodes", "nextCursor", opts...)
}

// Search calls Spotify Search (slug "spotify.search").
//
// Search Spotify for matching tracks, albums, artists, podcasts, and playlists by keyword.
func (n *SpotifyNamespace) Search(ctx context.Context, input SpotifySearchInput, opts ...RequestOption) (*RunResult[SpotifySearchData], error) {
	return runTyped[SpotifySearchData](ctx, n.client, "spotify.search", input, opts...)
}

// Track calls Spotify Track (slug "spotify.track").
//
// Fetch a Spotify track's play count, popularity, duration, and album details by track URL or ID.
func (n *SpotifyNamespace) Track(ctx context.Context, input SpotifyTrackInput, opts ...RequestOption) (*RunResult[SpotifyTrackData], error) {
	return runTyped[SpotifyTrackData](ctx, n.client, "spotify.track", input, opts...)
}
