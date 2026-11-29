package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type databaseRecovery struct {
	ChangedAt string `json:"changed_at"`
	Backup    string `json:"backup"`
	Result    string `json:"result"`
}

func writeRecoveryStatus(path string, event databaseRecovery) error {
	dir := path + ".recovery"
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, writeErr := temp.Write(body)
	if err = errors.Join(writeErr, temp.Sync(), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(dir, filepath.Base(event.Backup)+".json"))
}

func latestRecoveryStatus(path string) *databaseRecovery {
	dir := path + ".recovery"
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for index := len(files) - 1; index >= 0; index-- {
		file := files[index]
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, file.Name()))
		var event databaseRecovery
		if err == nil && json.Unmarshal(raw, &event) == nil {
			return &event
		}
	}
	return nil
}

func resetWithRecoveryStatus(ctx context.Context, path, backup string) error {
	event := databaseRecovery{ChangedAt: time.Now().UTC().Format(time.RFC3339), Backup: backup, Result: "reset_started"}
	if err := writeRecoveryStatus(path, event); err != nil {
		return err
	}
	resetErr := resetSQLiteDatabaseToEmpty(ctx, path, backup)
	event.Result = "recording_in_new_database"
	if resetErr != nil {
		event.Result = "reset_failed"
	}
	return errors.Join(resetErr, writeRecoveryStatus(path, event))
}
