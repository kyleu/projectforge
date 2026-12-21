package filter

import (
	"fmt"
	"maps"
	"net/url"

	"github.com/samber/lo"

	"projectforge.dev/projectforge/app/util"
)

const (
	PageSize = 100
	MaxRows  = 10000

	SuffixOrder      = ".o"
	SuffixLimit      = ".l"
	SuffixOffset     = ".x"
	SuffixDescending = ".d"
)

var (
	AllowedColumns     = map[string][]string{}
	TransformedColumns = map[string]map[string]string{}
)

type Params struct {
	Key       string    `json:"key"`
	Orderings Orderings `json:"orderings,omitempty"`
	Limit     int       `json:"limit,omitzero"`
	Offset    int       `json:"offset,omitzero"`
}

var ParamsNoLimit = &Params{Limit: -1}

func ParamsWithDefaultOrdering(key string, params *Params, orderings ...*Ordering) *Params {
	if params == nil {
		return &Params{Key: key, Orderings: orderings}
	}
	if params == ParamsNoLimit {
		return &Params{Key: key, Limit: -1, Orderings: orderings}
	}
	if len(params.Orderings) == 0 {
		params.Orderings = orderings
	}
	return params
}

func (p *Params) Sanitize(key string, defaultOrderings ...*Ordering) *Params {
	// The no-limit sentinel is shared by concurrent service calls.
	if p == nil || p == ParamsNoLimit {
		return ParamsWithDefaultOrdering(key, p, defaultOrderings...)
	}
	if p.Limit == 0 || p.Limit > MaxRows {
		p.Limit = PageSize
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	p.Orderings = util.ArrayRemoveNil(p.Orderings)
	if len(p.Orderings) == 0 {
		return p.CloneOrdering(defaultOrderings...)
	}
	if tx, ok := TransformedColumns[key]; ok {
		for k, v := range tx {
			if o := p.Orderings.Get(v); o != nil {
				o.Column = k
			}
		}
	}
	return p
}

func (p *Params) WithKey(key string) *Params {
	p.Key = key
	return p
}

func (p *Params) WithLimit(n int) *Params {
	p.Limit = n
	return p
}

func (p *Params) WithOffset(n int) *Params {
	p.Offset = n
	return p
}

func (p *Params) CloneOrdering(orderings ...*Ordering) *Params {
	if p == nil {
		return nil
	}
	return &Params{Key: p.Key, Orderings: orderings, Limit: p.Limit, Offset: p.Offset}
}

func (p *Params) CloneLimit(limit int) *Params {
	if p == nil {
		return nil
	}
	return &Params{Key: p.Key, Orderings: p.Orderings, Limit: limit, Offset: p.Offset}
}

func (p *Params) HasNextPage(count int) bool {
	if p == nil || p.Limit == 0 {
		return false
	}
	return count >= (p.Offset + p.Limit)
}

func (p *Params) NextPage() *Params {
	limit := p.Limit
	if limit == 0 {
		limit = PageSize
	}
	offset := max(p.Offset+limit, 0)
	return &Params{Key: p.Key, Orderings: p.Orderings, Limit: p.Limit, Offset: offset}
}

func (p *Params) HasPreviousPage() bool {
	return p != nil && p.Offset > 0
}

func (p *Params) PreviousPage() *Params {
	limit := p.Limit
	if limit == 0 {
		limit = PageSize
	}
	offset := max(p.Offset-limit, 0)
	return &Params{Key: p.Key, Orderings: p.Orderings, Limit: p.Limit, Offset: offset}
}

func (p *Params) GetOrdering(col string) *Ordering {
	return lo.FindOrElse(p.Orderings, nil, func(o *Ordering) bool {
		return o.Column == col
	})
}

func (p *Params) OrderByString() string {
	ret := lo.Map(p.Orderings, func(o *Ordering, _ int) string {
		var dir string
		if !o.Asc {
			dir = " desc"
		}
		col := o.Column
		tx := TransformedColumns[p.Key]
		if x, ok := tx[col]; ok {
			col = x
		}
		return fmt.Sprintf("%q%s", col, dir)
	})
	return util.StringJoin(ret, ", ")
}

func (p *Params) Filtered(key string, available []string, logger util.Logger) *Params {
	if available == nil {
		available = AllowedColumns[p.Key]
	}
	if len(available) == 0 {
		logger.Warnf("no columns available for [%s]", p.Key)
	}
	if len(available) == 1 && available[0] == "*" {
		return p
	}
	if len(p.Orderings) > 0 {
		allowed := Orderings{}
		tx, hasTX := TransformedColumns[key]
		lo.ForEach(p.Orderings, func(o *Ordering, _ int) {
			if hasTX {
				if v, set := tx[o.Column]; set {
					o.Column = v
				}
			}
			containsCol := lo.ContainsBy(available, func(c string) bool {
				return c == o.Column
			})
			if containsCol {
				allowed = append(allowed, o)
			} else if logger != nil {
				const msg = "no column [%s] for [%s] available in allowed columns [%s]"
				logger.Warnf(msg, o.Column, p.Key, util.StringArrayOxfordComma(available, "and"))
			}
		})
		return &Params{Key: p.Key, Orderings: allowed, Limit: p.Limit, Offset: p.Offset}
	}
	return p
}

func (p *Params) IsDefault() bool {
	return p.Offset == 0 && p.Limit == 0 && len(p.Orderings) == 0
}

func (p *Params) String() string {
	var ol string
	if p.Offset > 0 {
		ol += fmt.Sprintf("%d/", p.Offset)
	}
	if p.Limit > 0 {
		ol += fmt.Sprint(p.Limit)
	}
	ord := lo.Map(p.Orderings, func(o *Ordering, _ int) string {
		return o.String()
	})
	return fmt.Sprintf("%s(%s): %s", p.Key, ol, util.StringJoin(ord, " / "))
}

func (p *Params) ToQueryString(u *url.URL) string {
	if p == nil {
		return ""
	}

	if u == nil {
		return ""
	}

	ret := url.Values{}
	maps.Copy(ret, u.Query())

	ret.Del(p.Key + SuffixOrder)
	ret.Del(p.Key + SuffixLimit)
	ret.Del(p.Key + SuffixOffset)

	lo.ForEach(p.Orderings, func(o *Ordering, _ int) {
		s := o.Column
		if !o.Asc {
			s += SuffixDescending
		}
		ret.Add(p.Key+SuffixOrder, s)
	})

	if p.Limit != 0 && p.Limit != 1000 {
		ret.Add(p.Key+SuffixLimit, fmt.Sprint(p.Limit))
	}

	if p.Offset > 0 {
		ret.Add(p.Key+SuffixOffset, fmt.Sprint(p.Offset))
	}

	return ret.Encode()
}
