package locales

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"dlsitefilter/internal/domain/genres"
)

// GenreStore 读写同一目录下的标签、作品类型和向量，调用方在同步期间持有目录锁。
type GenreStore struct {
	dir string
}

// NewGenreStore 绑定已准备好的同步副本目录。
func NewGenreStore(dir string) *GenreStore {
	return &GenreStore{dir: dir}
}

type genreFile struct {
	name  string
	value any
}

func genreFiles(data *genres.Snapshot) []genreFile {
	return []genreFile{
		{"genre_table.json", &data.Genres},
		{"workformat.json", &data.Formats},
		{"genre_vec.json", &data.Vectors},
	}
}

// 只处理固定文件名的普通文件，同时排除目录链接及同一文件的多个别名。
func (s *GenreStore) inspect(files []genreFile) (map[string]os.FileInfo, error) {
	dir, err := os.Lstat(s.dir)
	if err != nil {
		return nil, err
	}
	if !dir.IsDir() || dir.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("invalid genre directory: %s", s.dir)
	}
	existing := make(map[string]os.FileInfo)
	for _, file := range files {
		for _, name := range []string{file.name, file.name + ".bak"} {
			info, err := os.Lstat(filepath.Join(s.dir, name))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("invalid genre file: %s", name)
			}
			for alias, prior := range existing {
				if os.SameFile(info, prior) {
					return nil, fmt.Errorf("aliased genre files: %s, %s", name, alias)
				}
			}
			existing[name] = info
		}
	}
	return existing, nil
}

// Load 允许从空目录启动或修补缺失向量。已有文件解析失败时保留原件并返回错误。
func (s *GenreStore) Load(ctx context.Context) (genres.Snapshot, error) {
	var data genres.Snapshot
	data.Genres = make(map[string]genres.Entry)
	data.Formats = make(map[string]genres.Entry)
	data.Vectors = make(map[string][]float64)
	files := genreFiles(&data)
	existing, err := s.inspect(files)
	if err != nil {
		return genres.Snapshot{}, err
	}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return genres.Snapshot{}, err
		}
		if existing[file.name] == nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.dir, file.name))
		if err != nil {
			return genres.Snapshot{}, err
		}
		if err := json.Unmarshal(raw, file.value); err != nil {
			return genres.Snapshot{}, fmt.Errorf("decode %s: %w", file.name, err)
		}
		if data.Genres == nil || data.Formats == nil || data.Vectors == nil {
			return genres.Snapshot{}, fmt.Errorf("unexpected null in %s", file.name)
		}
	}
	return data, nil
}

type genreMove struct{ from, to string }

// Save 在同一文件系统暂存并校验完整快照，通过后轮换上一套备份。
func (s *GenreStore) Save(ctx context.Context, data genres.Snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	files := genreFiles(&data)
	existing, err := s.inspect(files)
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(s.dir, ".genres-*")
	if err != nil {
		return fmt.Errorf("prepare genre files: %w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(stage)
		}
	}()
	var moves []genreMove
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		tmp := filepath.Join(stage, file.name)
		raw, err := json.Marshal(file.value)
		if err != nil {
			return fmt.Errorf("encode %s: %w", file.name, err)
		}
		if err := os.WriteFile(tmp, raw, 0600); err != nil {
			return err
		}
		dst := filepath.Join(s.dir, file.name)
		if existing[file.name+".bak"] != nil {
			moves = append(moves, genreMove{dst + ".bak", tmp + ".bak"})
		}
		if existing[file.name] != nil {
			moves = append(moves, genreMove{dst, dst + ".bak"})
		}
		moves = append(moves, genreMove{tmp, dst})
	}
	if _, err := Load(stage); err != nil {
		return fmt.Errorf("verify translations: %w", err)
	}
	if _, _, err := LoadSpace(stage); err != nil {
		return fmt.Errorf("verify vectors: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err, rollbackErr := publishGenres(moves)
	if rollbackErr != nil {
		cleanup = false
		return errors.Join(err, fmt.Errorf("restore genre files from %s: %w", stage, rollbackErr))
	}
	return err
}

// 切换期间不处理取消信号。失败时逆序撤销已经完成的移动，包括旧备份的轮换。
func publishGenres(moves []genreMove) (error, error) {
	for i, move := range moves {
		if err := os.Rename(move.from, move.to); err != nil {
			var rollbackErr error
			for j := i - 1; j >= 0; j-- {
				undo := moves[j]
				rollbackErr = errors.Join(rollbackErr, os.Rename(undo.to, undo.from))
			}
			return fmt.Errorf("publish genre files: %w", err), rollbackErr
		}
	}
	return nil, nil
}
