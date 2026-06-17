package mapper

import (
	"github.com/matveevsa/user_auth/internal/model"
	repomodel "github.com/matveevsa/user_auth/internal/repository/model"
)

func UserToRepoUser(user model.User) repomodel.User {
	return repomodel.User{
		ID:           user.ID,
		Login:        user.Login,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
	}
}

func RepoUserToUser(user repomodel.User) model.User {
	return model.User{
		ID:           user.ID,
		Login:        user.Login,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
	}
}
func RefreshTokenToRepoRefresh(refreshToken model.RefreshToken) repomodel.RefreshToken {
	return repomodel.RefreshToken{
		ID:        refreshToken.ID,
		UserID:    refreshToken.UserID,
		Token:     refreshToken.Token,
		ExpiresAt: refreshToken.ExpiresAt,
		RevokedAt: refreshToken.RevokedAt,
		CreatedAt: refreshToken.CreatedAt,
	}
}

func RepoRefreshTokenToRefersh(repoRefresh repomodel.RefreshToken) model.RefreshToken {
	return model.RefreshToken{
		ID:        repoRefresh.ID,
		UserID:    repoRefresh.UserID,
		Token:     repoRefresh.Token,
		ExpiresAt: repoRefresh.ExpiresAt,
		RevokedAt: repoRefresh.RevokedAt,
		CreatedAt: repoRefresh.CreatedAt,
	}
}
