package torrent

import (
	"heart/internal/api/metadata"
	"heart/internal/extension"
	"heart/internal/torrents/animetosho"
	"heart/internal/torrents/nyaa"
	"heart/internal/torrents/seadex"
	"heart/internal/util"
	"testing"
)

func getTestRepo(t *testing.T) *Repository {
	logger := util.NewLogger()
	metadataProvider := metadata.GetMockProvider(t)

	extensionBank := extension.NewUnifiedBank()

	extensionBank.Set("nyaa", extension.NewAnimeTorrentProviderExtension(&extension.Extension{
		ID:       "nyaa",
		Name:     "Nyaa",
		Version:  "1.0.0",
		Language: extension.LanguageGo,
		Type:     extension.TypeAnimeTorrentProvider,
		Author:   "Heart",
	}, nyaa.NewProvider(logger, nyaa.CategoryAnimeEng)))

	extensionBank.Set("nyaa-sukebei", extension.NewAnimeTorrentProviderExtension(&extension.Extension{
		ID:       "nyaa-sukebei",
		Name:     "Nyaa Sukebei",
		Version:  "1.0.0",
		Language: extension.LanguageGo,
		Type:     extension.TypeAnimeTorrentProvider,
		Author:   "Heart",
	}, nyaa.NewSukebeiProvider(logger)))

	extensionBank.Set("animetosho", extension.NewAnimeTorrentProviderExtension(&extension.Extension{
		ID:       "animetosho",
		Name:     "AnimeTosho",
		Version:  "1.0.0",
		Language: extension.LanguageGo,
		Type:     extension.TypeAnimeTorrentProvider,
		Author:   "Heart",
	}, animetosho.NewProvider(logger)))

	extensionBank.Set("seadex", extension.NewAnimeTorrentProviderExtension(&extension.Extension{
		ID:       "seadex",
		Name:     "SeaDex",
		Version:  "1.0.0",
		Language: extension.LanguageGo,
		Type:     extension.TypeAnimeTorrentProvider,
		Author:   "Heart",
	}, seadex.NewProvider(logger)))

	repo := NewRepository(&NewRepositoryOptions{
		Logger:           logger,
		MetadataProvider: metadataProvider,
	})

	repo.InitExtensionBank(extensionBank)

	repo.SetSettings(&RepositorySettings{
		DefaultAnimeProvider: ProviderAnimeTosho,
	})

	return repo
}
