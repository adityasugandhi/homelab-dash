package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

type ContainerInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	Status  string `json:"status"`
	Created int64  `json:"created"`
}

type ContainersResponse struct {
	Containers []ContainerInfo `json:"containers"`
}

func listContainers() ([]ContainerInfo, error) {
	// connects to same sockets as the docker ps uses.
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}
	defer cli.Close()

	containers, err := cli.ContainerList(context.Background(), container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	var containerInfos []ContainerInfo
	for _, container := range containers {
		containerInfos = append(containerInfos, ContainerInfo{
			ID:      container.ID,
			Name:    strings.TrimPrefix(container.Names[0], "/"),
			Image:   container.Image,
			Status:  container.Status,
			Created: container.Created,
		})
	}

	return containerInfos, nil
}

func handleContainers(w http.ResponseWriter, r *http.Request) {

	containers, err := listContainers()
	if err != nil {
		http.Error(w, "Failed to list containers", http.StatusInternalServerError)
		return
	}

	response := ContainersResponse{Containers: containers}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
