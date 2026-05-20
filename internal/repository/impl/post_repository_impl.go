package repository_impl

import (
	"context"
	"database/sql"
	errors "jonathangunawan30/threadly/internal/error"
	"jonathangunawan30/threadly/internal/model"
	"jonathangunawan30/threadly/internal/repository"

	"github.com/sirupsen/logrus"
)

type PostRepositoryImpl struct {
	log *logrus.Logger
}

func NewPostRepository(log *logrus.Logger) repository.PostRepository {
	return &PostRepositoryImpl{log: log}
}

func (p *PostRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, post *model.Post) (*model.Post, error) {
	query := "INSERT INTO posts (user_id, caption) VALUES (?,?)"

	result, err := tx.ExecContext(ctx, query, post.UserID, post.Caption)
	if err != nil {
		p.log.Errorf("failed to exec context: %v", err)
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		p.log.Errorf("failed to get last insert id: %v", err)
		return nil, err
	}

	post.ID = int(id)

	return post, nil
}

func (p *PostRepositoryImpl) GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Post, error) {
	query := "SELECT id, user_id, caption FROM posts"

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		p.log.Errorf("failed to query: %v", err)
		return nil, err
	}
	defer rows.Close()

	var posts []*model.Post
	for rows.Next() {
		post := &model.Post{}
		err = rows.Scan(&post.ID, &post.UserID, &post.Caption)
		if err != nil {
			p.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (p *PostRepositoryImpl) GetDetail(ctx context.Context, tx *sql.Tx, postID int) (*model.Post, error) {
	query := "SELECT posts.id, posts.user_id, posts.caption, comments.id, comments.comment FROM posts LEFT JOIN comments ON posts.id = comments.post_id WHERE posts.id = ?"

	rows, err := tx.QueryContext(ctx, query, postID)
	if err != nil {
		p.log.Errorf("failed to query: %v", err)
		return nil, err
	}
	defer rows.Close()

	var post *model.Post
	for rows.Next() {
		var commentID sql.NullInt32
		var commentText sql.NullString

		if post == nil {
			post = &model.Post{}
		}

		err = rows.Scan(&post.ID, &post.UserID, &post.Caption, &commentID, &commentText)
		if err != nil {
			p.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}

		if commentID.Valid {
			post.Comment = append(post.Comment, &model.Comment{
				ID:      int(commentID.Int32),
				Comment: commentText.String,
			})
		}

	}

	if post == nil {
		return nil, errors.PostNotFound
	}

	return post, nil
}

func (p *PostRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, post *model.Post) (*model.Post, error) {
	currentPost, err := p.GetDetail(ctx, tx, post.ID)
	if err != nil {
		return nil, err
	}

	query := "UPDATE posts SET caption = ? WHERE id = ?"
	_, err = tx.ExecContext(ctx, query, post.Caption, post.ID)
	if err != nil {
		p.log.Errorf("failed to exec context: %v", err)
		return nil, err
	}

	currentPost.Caption = post.Caption
	return currentPost, nil
}

func (p *PostRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, postID int) error {
	query := "DELETE FROM posts WHERE id = ?"

	result, err := tx.ExecContext(ctx, query, postID)
	if err != nil {
		p.log.Errorf("failed to exec context: %v", err)
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		p.log.Errorf("failed to get rows affected: %v", err)
		return err
	}

	if affected == 0 {
		return errors.PostNotFound
	}

	return nil
}
