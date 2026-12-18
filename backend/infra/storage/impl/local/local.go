/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package local

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/coze-dev/coze-studio/backend/infra/storage"
)

type localClient struct {
	baseDir string
}

func New(_ context.Context, baseDir string) (storage.Storage, error) {
	return newLocalClient(baseDir)
}

func newLocalClient(baseDir string) (*localClient, error) {
	if baseDir == "" {
		baseDir = "./resources/storage"
	}
	absDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return nil, err
	}
	return &localClient{baseDir: absDir}, nil
}

func (l *localClient) resolvePath(objectKey string) (string, error) {
	cleanKey := filepath.Clean(strings.TrimLeft(objectKey, "/\\"))
	if cleanKey == "." || cleanKey == ".." || strings.HasPrefix(cleanKey, ".."+string(filepath.Separator)) {
		return "", errors.New("invalid object key")
	}
	return filepath.Join(l.baseDir, cleanKey), nil
}

func (l *localClient) PutObject(ctx context.Context, objectKey string, content []byte, opts ...storage.PutOptFn) error {
	path, err := l.resolvePath(objectKey)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func (l *localClient) PutObjectWithReader(ctx context.Context, objectKey string, content io.Reader, opts ...storage.PutOptFn) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	return l.PutObject(ctx, objectKey, data, opts...)
}

func (l *localClient) GetObject(ctx context.Context, objectKey string) ([]byte, error) {
	path, err := l.resolvePath(objectKey)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, storage.ErrObjectNotFound
	}
	return data, err
}

func (l *localClient) DeleteObject(ctx context.Context, objectKey string) error {
	path, err := l.resolvePath(objectKey)
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (l *localClient) GetObjectUrl(ctx context.Context, objectKey string, opts ...storage.GetOptFn) (string, error) {
	return "/local_storage/" + strings.TrimLeft(filepath.ToSlash(objectKey), "/"), nil
}

func (l *localClient) HeadObject(ctx context.Context, objectKey string, opts ...storage.GetOptFn) (*storage.FileInfo, error) {
	path, err := l.resolvePath(objectKey)
	if err != nil {
		return nil, err
	}
	stat, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, storage.ErrObjectNotFound
	}
	if err != nil {
		return nil, err
	}
	data, _ := os.ReadFile(path)
	sum := md5.Sum(data)
	info := &storage.FileInfo{
		Key:          objectKey,
		LastModified: stat.ModTime(),
		ETag:         hex.EncodeToString(sum[:]),
		Size:         stat.Size(),
	}
	opt := &storage.GetOption{}
	for _, fn := range opts {
		fn(opt)
	}
	if opt.WithURL {
		info.URL, _ = l.GetObjectUrl(ctx, objectKey, opts...)
	}
	return info, nil
}

func (l *localClient) ListAllObjects(ctx context.Context, prefix string, opts ...storage.GetOptFn) ([]*storage.FileInfo, error) {
	var files []*storage.FileInfo
	normPrefix := strings.TrimLeft(filepath.ToSlash(prefix), "/")
	err := filepath.WalkDir(l.baseDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(l.baseDir, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if normPrefix != "" && !strings.HasPrefix(key, normPrefix) {
			return nil
		}
		stat, err := d.Info()
		if err != nil {
			return err
		}
		files = append(files, &storage.FileInfo{
			Key:          key,
			LastModified: stat.ModTime(),
			Size:         stat.Size(),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Key < files[j].Key
	})
	return files, nil
}

func (l *localClient) ListObjectsPaginated(ctx context.Context, input *storage.ListObjectsPaginatedInput, opts ...storage.GetOptFn) (*storage.ListObjectsPaginatedOutput, error) {
	all, err := l.ListAllObjects(ctx, input.Prefix, opts...)
	if err != nil {
		return nil, err
	}
	start := 0
	if input.Cursor != "" {
		if parsed, err := strconv.Atoi(input.Cursor); err == nil && parsed > 0 {
			start = parsed
		}
	}
	if start >= len(all) {
		return &storage.ListObjectsPaginatedOutput{}, nil
	}
	pageSize := input.PageSize
	if pageSize <= 0 {
		pageSize = len(all) - start
	}
	end := start + pageSize
	isTruncated := end < len(all)
	if !isTruncated {
		end = len(all)
	}
	nextCursor := ""
	if isTruncated {
		nextCursor = strconv.Itoa(end)
	}
	return &storage.ListObjectsPaginatedOutput{
		Files:       all[start:end],
		Cursor:      nextCursor,
		IsTruncated: isTruncated,
	}, nil
}
