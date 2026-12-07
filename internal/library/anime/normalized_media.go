package anime

import (
	"heart/internal/api/anilist"
	"heart/internal/util/result"
)

type NormalizedMedia struct {
	*anilist.BaheartAnime
}

type NormalizedMediaCache struct {
	*result.Cache[int, *NormalizedMedia]
}

func NewNormalizedMedia(m *anilist.BaheartAnime) *NormalizedMedia {
	return &NormalizedMedia{
		BaheartAnime: m,
	}
}

func NewNormalizedMediaCache() *NormalizedMediaCache {
	return &NormalizedMediaCache{result.NewCache[int, *NormalizedMedia]()}
}
