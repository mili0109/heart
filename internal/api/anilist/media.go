package anilist

import (
	"heart/internal/util/result"
)

type BaheartAnimeCache struct {
	*result.Cache[int, *BaheartAnime]
}

// NewBaheartAnimeCache returns a new result.Cache[int, *BaheartAnime].
// It is used to temporarily store the results of FetchMediaTree calls.
func NewBaheartAnimeCache() *BaheartAnimeCache {
	return &BaheartAnimeCache{result.NewCache[int, *BaheartAnime]()}
}

type CompleteAnimeCache struct {
	*result.Cache[int, *CompleteAnime]
}

// NewCompleteAnimeCache returns a new result.Cache[int, *CompleteAnime].
// It is used to temporarily store the results of FetchMediaTree calls.
func NewCompleteAnimeCache() *CompleteAnimeCache {
	return &CompleteAnimeCache{result.NewCache[int, *CompleteAnime]()}
}
