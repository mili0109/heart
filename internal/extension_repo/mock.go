package extension_repo

import (
	"heart/internal/events"
	"heart/internal/extension"
	"heart/internal/manga/providers"
	"heart/internal/onlinestream/providers"
	"heart/internal/torrents/animetosho"
	"heart/internal/torrents/nyaa"
	"heart/internal/torrents/seadex"
	"heart/internal/util"
	"heart/internal/util/filecache"
	"testing"
)

func GetMockExtensionRepository(t *testing.T) *Repository {
	logger := util.NewLogger()
	filecacher, _ := filecache.NewCacher(t.TempDir())
	extensionRepository := NewRepository(&NewRepositoryOptions{
		Logger:         logger,
		ExtensionDir:   t.TempDir(),
		WSEventManager: events.NewMockWSEventManager(logger),
		FileCacher:     filecacher,
	})

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "comick",
		Name:        "ComicK",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeMangaProvider,
		Author:      "Heart",
		Description: "",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/comick.webp",
	}, manga_providers.NewComicK(logger))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "comick-multi",
		Name:        "ComicK (Multi)",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeMangaProvider,
		Author:      "Heart",
		Description: "",
		Lang:        "multi",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/comick.webp",
	}, manga_providers.NewComicKMulti(logger))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "mangapill",
		Name:        "Mangapill",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeMangaProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/mangapill.png",
	}, manga_providers.NewMangapill(logger))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "mangadex",
		Name:        "Mangadex",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeMangaProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/mangadex.png",
	}, manga_providers.NewMangadex(logger))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "manganato",
		Name:        "Manganato",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeMangaProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/manganato.png",
	}, manga_providers.NewManganato(logger))

	//
	// Built-in online stream providers
	//

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "gogoanime",
		Name:        "Gogoanime",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeOnlinestreamProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/gogoanime.png",
	}, onlinestream_providers.NewGogoanime(logger))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "zoro",
		Name:        "Hianime",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeOnlinestreamProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/hianime.png",
	}, onlinestream_providers.NewZoro(logger))

	//
	// Built-in torrent providers
	//

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "nyaa",
		Name:        "Nyaa",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeAnimeTorrentProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/nyaa.png",
	}, nyaa.NewProvider(logger, nyaa.CategoryAnimeEng))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "nyaa-sukebei",
		Name:        "Nyaa Sukebei",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeAnimeTorrentProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/nyaa.png",
	}, nyaa.NewSukebeiProvider(logger))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "animetosho",
		Name:        "AnimeTosho",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeAnimeTorrentProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/animetosho.png",
	}, animetosho.NewProvider(logger))

	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          "seadex",
		Name:        "SeaDex",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeAnimeTorrentProvider,
		Author:      "Heart",
		Lang:        "en",
		Icon:        "https://raw.githubusercontent.com/mili0109/heart/main/assets/icons/seadex.png",
	}, seadex.NewProvider(logger))

	return extensionRepository
}
