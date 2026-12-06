package config

const (
	jwtName  = "DEVISE_JWT_SECRET_KEY"
	baseName = "SECRET_KEY_BASE"
)

type authKeysCase struct {
	name         string
	jwtKey       string
	secretBase   string
	wantErr      bool
	wantContains []string
	wantAbsent   []string
}

func authKeysCases() []authKeysCase {
	return []authKeysCase{
		{
			name:       "両方の鍵が設定されているとnilになる",
			jwtKey:     "jwt-secret",
			secretBase: "secret-key-base",
		},
		{
			name:         "JWTの鍵が空だとエラーになる",
			jwtKey:       "",
			secretBase:   "secret-key-base",
			wantErr:      true,
			wantContains: []string{jwtName},
			wantAbsent:   []string{baseName, "secret-key-base"},
		},
		{
			name:         "SecretKeyBaseが空だとエラーになる",
			jwtKey:       "jwt-secret",
			secretBase:   "",
			wantErr:      true,
			wantContains: []string{baseName},
			wantAbsent:   []string{jwtName, "jwt-secret"},
		},
		{
			name:         "両方空だとどちらの環境変数名も含むエラーになる",
			wantErr:      true,
			wantContains: []string{jwtName, baseName},
		},
		{
			name:         "空白のみの鍵は空とみなしてエラーになる",
			jwtKey:       "   ",
			secretBase:   "\t\n",
			wantErr:      true,
			wantContains: []string{jwtName, baseName},
		},
	}
}
