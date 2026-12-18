package anyapi

import (
	"context"
	"encoding/json"
	"fmt"
)

type pageFetcher struct {
	client          *Client
	slug            string
	baseInput       map[string]json.RawMessage
	wireRO          requestOptions
	itemsField      string
	nextCursorField string
}

type pageFetchResult struct {
	result     *RunResult[json.RawMessage]
	data       map[string]json.RawMessage
	nextCursor string
}

func marshalInputToMap(input any) (map[string]json.RawMessage, error) {
	if input == nil {
		return map[string]json.RawMessage{}, nil
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, &AnyAPIError{Message: "marshal input: " + err.Error(), Status: 0}
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &values); err != nil {
		return nil, &AnyAPIError{Message: "paginate input must be a JSON object", Status: 0}
	}
	if values == nil {
		values = map[string]json.RawMessage{}
	}
	return values, nil
}

func (f *pageFetcher) fetch(ctx context.Context, cursor string, pageNumber int) (*pageFetchResult, error) {
	input := make(map[string]json.RawMessage, len(f.baseInput)+1)
	for key, value := range f.baseInput {
		input[key] = value
	}
	if cursor != "" {
		encoded, _ := json.Marshal(cursor)
		input["cursor"] = encoded
	}
	ro := f.wireRO
	if ro.idempotencyKey != nil {
		key, err := pageIdempotencyKey(*ro.idempotencyKey, pageNumber)
		if err != nil {
			return nil, err
		}
		ro.idempotencyKey = &key
	}
	result, err := f.client.runRawResult(ctx, f.slug, input, ro)
	if err != nil {
		return nil, err
	}
	data := pageData(result)
	nextCursor := ""
	if data != nil {
		if raw, ok := data[f.nextCursorField]; ok {
			var value string
			if err := json.Unmarshal(raw, &value); err == nil {
				nextCursor = value
			}
		}
	}
	return &pageFetchResult{result: result, data: data, nextCursor: nextCursor}, nil
}

func pageData(result *RunResult[json.RawMessage]) map[string]json.RawMessage {
	if result == nil || result.Output == nil || !result.Output.Found {
		return nil
	}
	raw := result.Output.Data
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil
	}
	return data
}

func pageItems(data map[string]json.RawMessage, itemsField string) []json.RawMessage {
	if data == nil {
		return nil
	}
	raw, ok := data[itemsField]
	if !ok {
		return nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	return items
}

// Paginator walks a cursor-paginated SKU. Next yields flattened items across pages and
// Pages returns an independent whole-page iterator. A Paginator is not safe for concurrent
// use. Options.MaxItems caps total items yielded client-side and is not sent to the wire.
type Paginator[Item, Data any] struct {
	fetcher  *pageFetcher
	initErr  error
	maxItems *int

	started      bool
	done         bool
	pageNumber   int
	nextCursor   string
	hasMore      bool
	pendingItems []json.RawMessage
	pendingIndex int
	yielded      int
}

func newPaginator[Item, Data any](client *Client, slug string, input any, itemsField, nextCursorField string, opts ...RequestOption) *Paginator[Item, Data] {
	p := &Paginator[Item, Data]{}
	ro, err := resolveRequestOptions(opts)
	if err != nil {
		p.initErr = err
		return p
	}
	baseInput, err := marshalInputToMap(input)
	if err != nil {
		p.initErr = err
		return p
	}
	wireRO := ro
	wireRO.maxItems = nil
	p.maxItems = ro.maxItems
	p.fetcher = &pageFetcher{
		client:          client,
		slug:            slug,
		baseInput:       baseInput,
		wireRO:          wireRO,
		itemsField:      itemsField,
		nextCursorField: nextCursorField,
	}
	return p
}

func (p *Paginator[Item, Data]) applyPage(page *pageFetchResult) {
	p.pendingItems = pageItems(page.data, p.fetcher.itemsField)
	p.pendingIndex = 0
	p.hasMore = page.data != nil && page.nextCursor != ""
	p.nextCursor = page.nextCursor
}

// Next returns the next item across pages. ok is false when iteration is complete.
func (p *Paginator[Item, Data]) Next(ctx context.Context) (item Item, ok bool, err error) {
	var zero Item
	if p == nil {
		return zero, false, &AnyAPIError{Message: "nil paginator", Status: 0}
	}
	if p.initErr != nil {
		return zero, false, p.initErr
	}
	if p.done {
		return zero, false, nil
	}
	for {
		if p.maxItems != nil && p.yielded >= *p.maxItems {
			p.done = true
			return zero, false, nil
		}
		if p.pendingIndex < len(p.pendingItems) {
			var value Item
			if err := json.Unmarshal(p.pendingItems[p.pendingIndex], &value); err != nil {
				p.done = true
				return zero, false, fmt.Errorf("decode paginated item: %w", err)
			}
			p.pendingIndex++
			p.yielded++
			return value, true, nil
		}
		if !p.started {
			page, err := p.fetcher.fetch(ctx, "", 1)
			if err != nil {
				return zero, false, err
			}
			p.started = true
			p.pageNumber = 1
			p.applyPage(page)
			continue
		}
		if p.hasMore {
			cursor := p.nextCursor
			nextPage := p.pageNumber + 1
			page, err := p.fetcher.fetch(ctx, cursor, nextPage)
			if err != nil {
				return zero, false, err
			}
			p.pageNumber = nextPage
			p.applyPage(page)
			continue
		}
		p.done = true
		return zero, false, nil
	}
}

// All drains the paginator and returns every yielded item.
func (p *Paginator[Item, Data]) All(ctx context.Context) ([]Item, error) {
	var out []Item
	for {
		item, ok, err := p.Next(ctx)
		if err != nil {
			return out, err
		}
		if !ok {
			return out, nil
		}
		out = append(out, item)
	}
}

// Pages returns a fresh whole-page iterator starting from page 1.
func (p *Paginator[Item, Data]) Pages() *PageIterator[Data] {
	it := &PageIterator[Data]{}
	if p == nil {
		it.initErr = &AnyAPIError{Message: "nil paginator", Status: 0}
		return it
	}
	it.fetcher = p.fetcher
	it.initErr = p.initErr
	return it
}

// PageIterator walks whole RunResult pages for one paginated SKU.
type PageIterator[Data any] struct {
	fetcher *pageFetcher
	initErr error

	started    bool
	done       bool
	pageNumber int
	nextCursor string
	hasNext    bool
}

// Next returns the next page result. The final empty page is returned before ok becomes
// false on the following call.
func (it *PageIterator[Data]) Next(ctx context.Context) (*RunResult[Data], bool, error) {
	if it == nil {
		return nil, false, &AnyAPIError{Message: "nil page iterator", Status: 0}
	}
	if it.initErr != nil {
		return nil, false, it.initErr
	}
	if it.done {
		return nil, false, nil
	}
	var page *pageFetchResult
	var err error
	if !it.started {
		page, err = it.fetcher.fetch(ctx, "", 1)
		if err != nil {
			return nil, false, err
		}
		it.started = true
		it.pageNumber = 1
	} else if it.hasNext {
		cursor := it.nextCursor
		nextPage := it.pageNumber + 1
		page, err = it.fetcher.fetch(ctx, cursor, nextPage)
		if err != nil {
			return nil, false, err
		}
		it.pageNumber = nextPage
	} else {
		it.done = true
		return nil, false, nil
	}
	it.hasNext = page.data != nil && page.nextCursor != ""
	it.nextCursor = page.nextCursor
	typed, err := convertRawPageResult[Data](page.result)
	if err != nil {
		return nil, false, err
	}
	if !it.hasNext {
		it.done = true
	}
	return typed, true, nil
}
