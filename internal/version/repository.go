package version

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByPlatform(platform string) (*AppVersion, error) {
	row := r.db.QueryRow(`
		SELECT platform, latest_version, min_supported_version
		FROM app_versions
		WHERE platform = ?
`, platform)

	var v AppVersion
	err := row.Scan(
		&v.Platform,
		&v.LatestVersion,
		&v.MinSupportedVersion,
	)

	if err != nil {
		return nil, err
	}

	return &v, nil
}

func (r *Repository) Upsert(v AppVersion) error {
	_, err := r.db.Exec(`
		INSERT INTO app_versions (platform, latest_version, min_supported_version)
		VALUES (?, ?, ?)
		ON CONFLICT(platform) DO UPDATE SET
		 	latest_version = excluded.latest_version,
		 	min_supported_version = excluded.min_supported_version,
		 	updated_at = CURRENT_TIMESTAMP
`,
		v.Platform,
		v.LatestVersion,
		v.MinSupportedVersion,
	)

	return err
}

func (r *Repository) Update(v AppVersion) error {
	res, err := r.db.Exec(`
		UPDATE app_versions
		SET latest_version = ?, min_supported_version = ?, updated_at = CURRENT_TIMESTAMP
		WHERE platform = ?
`,
		v.LatestVersion,
		v.MinSupportedVersion,
		v.Platform,
	)
	if err != nil {
		return err
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *Repository) Delete(platform string) error {
	res, err := r.db.Exec(`
		DELETE FROM app_versions
		WHERE platform = ?
`, platform)
	if err != nil {
		return err
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
