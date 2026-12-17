package nodeagent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type enrollment struct {
	NodeID string `json:"node_id"`
	Token string `json:"node_token"`
	HeartbeatInterval int `json:"heartbeat_interval_seconds"`
}

type credentials struct {
	APIURL string `json:"api_url"`
	NodeID string `json:"node_id"`
	Token string `json:"token"`
}

func Connect(ctx context.Context, apiURL, enrollmentToken string) error {
	apiURL = strings.TrimRight(strings.TrimSpace(apiURL), "/")
	if !strings.HasPrefix(apiURL, "https://") {
		return errors.New("LinuxVerse API URL must use HTTPS")
	}
	info := Inspect()
	statePath, err := credentialsPath()
	if err != nil { return err }
	creds, err := loadCredentials(statePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) { return err }
	client := &http.Client{Timeout: 12 * time.Second}

	if creds.NodeID != "" && (creds.Token == "" || creds.APIURL == "") {
		return errors.New("saved Verse Node credentials are incomplete; remove the local node.json file and pair again")
	}
	if creds.NodeID == "" || creds.APIURL != apiURL {
		if enrollmentToken == "" { return errors.New("enrollment token is required for first-time node pairing") }
		payload, _ := json.Marshal(map[string]string{
			"hostname": info.Hostname, "os": info.OS, "architecture": info.Arch, "agent_version": info.Agent,
		})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, apiURL+"/api/nodes/enroll", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+enrollmentToken)
		res, err := client.Do(req)
		if err != nil { return fmt.Errorf("enroll node: %w", err) }
		if res.StatusCode != http.StatusCreated {
			res.Body.Close()
			return fmt.Errorf("enrollment rejected: HTTP %d", res.StatusCode)
		}
		var result enrollment
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			res.Body.Close()
			return fmt.Errorf("decode enrollment response: %w", err)
		}
		res.Body.Close()
		if result.NodeID == "" || result.Token == "" { return errors.New("API returned incomplete node credentials") }
		creds = credentials{APIURL: apiURL, NodeID: result.NodeID, Token: result.Token}
		if err := saveCredentials(statePath, creds); err != nil { return err }
		fmt.Printf("Node paired successfully. Node ID: %s\n", creds.NodeID)
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if err := sendHeartbeat(ctx, client, creds); err != nil {
			fmt.Fprintf(os.Stderr, "Verse Node heartbeat failed: %v\n", err)
		} else {
			fmt.Printf("Verse Node %s: heartbeat accepted\n", creds.NodeID)
		}
		select {
		case <-ctx.Done(): return nil
		case <-ticker.C:
		}
	}
}

func sendHeartbeat(ctx context.Context, client *http.Client, creds credentials) error {
	info := Inspect()
	body, _ := json.Marshal(map[string]any{
		"node_id": creds.NodeID,
		"agent_version": AgentVersion,
		"hostname": info.Hostname,
		"os": info.OS,
		"architecture": info.Arch,
		"providers": info.Providers,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, creds.APIURL+"/api/nodes/heartbeat", bytes.NewReader(body))
	if err != nil { return err }
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+creds.Token)
	res, err := client.Do(req)
	if err != nil { return err }
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK { return fmt.Errorf("API returned HTTP %d", res.StatusCode) }
	return nil
}

func credentialsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil { return "", err }
	return filepath.Join(dir, "linuxverse", "node.json"), nil
}

func loadCredentials(path string) (credentials, error) {
	var value credentials
	data, err := os.ReadFile(path)
	if err != nil { return value, err }
	err = json.Unmarshal(data, &value)
	return value, err
}

func saveCredentials(path string, value credentials) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil { return fmt.Errorf("create node config directory: %w", err) }
	if err := os.Chmod(filepath.Dir(path), 0o700); err != nil { return fmt.Errorf("secure node config directory: %w", err) }
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil { return err }
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil { return err }
	if err := os.Chmod(tmp, 0o600); err != nil { _ = os.Remove(tmp); return err }
	if err := os.Rename(tmp, path); err != nil { _ = os.Remove(tmp); return err }
	return nil
}
