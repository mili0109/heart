package local

import (
	"path/filepath"
	"heart/internal/api/anilist"
	"heart/internal/api/metadata"
	"heart/internal/database/db"
	"heart/internal/events"
	"heart/internal/extension_repo"
	"heart/internal/manga"
	"heart/internal/platforms/anilist_platform"
	"heart/internal/test_utils"
	"heart/internal/util"
	"testing"

	"github.com/stretchr/testify/require"
)

func GetMockManager(t *testing.T, db *db.Database) Manager {
	logger := util.NewLogger()
	metadataProvider := metadata.GetMockProvider(t)
	extensionRepository := extension_repo.GetMockExtensionRepository(t)
	mangaRepository := manga.GetMockRepository(t, db)

	mangaRepository.InitExtensionBank(extensionRepository.GetExtensionBank())

	wsEventManager := events.NewMockWSEventManager(logger)
	anilistClient := anilist.NewMockAnilistClient()
	anilistPlatform := anilist_platform.NewAnilistPlatform(anilistClient, logger)

	localDir := filepath.Join(test_utils.ConfigData.Path.DataDir, "offline")
	assetsDir := filepath.Join(test_utils.ConfigData.Path.DataDir, "offline", "assets")

	m, err := NewManager(&NewManagerOptions{
		LocalDir:         localDir,
		AssetDir:         assetsDir,
		Logger:           util.NewLogger(),
		MetadataProvider: metadataProvider,
		MangaRepository:  mangaRepository,
		Database:         db,
		WSEventManager:   wsEventManager,
		AnilistPlatform:  anilistPlatform,
		IsOffline:        false,
	})
	require.NoError(t, err)

	return m
}
