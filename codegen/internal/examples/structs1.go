package codegen

import (
	"heart/internal/api/anilist"
	hibiketorrent "heart/internal/extension/hibike/torrent"
)

//type Struct1 struct {
//	Struct2
//}
//
//type Struct2 struct {
//	Text string `json:"text"`
//}

//type Struct3 []string

type Struct4 struct {
	Torrents    []hibiketorrent.AnimeTorrent `json:"torrents"`
	Destination string                       `json:"destination"`
	SmartSelect struct {
		Enabled               bool  `json:"enabled"`
		MissingEpisodeNumbers []int `json:"missingEpisodeNumbers"`
	} `json:"smartSelect"`
	Media *anilist.BaheartAnime `json:"media"`
}
