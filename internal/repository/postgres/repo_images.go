package postgres

import "context"

type Image struct {
	ID int64
	Filename string
	ContentType string
	Data []byte
}

func (r *Repo) SaveImage(ctx context.Context, ownerTgID int64, filename, contentType string, data []byte) (int64, error) {
	var id int64
	err := r.Pool.QueryRow(ctx, `INSERT INTO images (owner_tg_id, filename, content_type, data) VALUES ($1,$2,$3,$4) RETURNING id`, ownerTgID, filename, contentType, data).Scan(&id)
	return id, err
}

func (r *Repo) GetImage(ctx context.Context, id int64) (*Image, error) {
	var im Image
	err := r.Pool.QueryRow(ctx, `SELECT id, coalesce(filename,''), coalesce(content_type,'application/octet-stream'), data FROM images WHERE id=$1`, id).Scan(&im.ID, &im.Filename, &im.ContentType, &im.Data)
	if err != nil { return nil, err }
	return &im, nil
}
