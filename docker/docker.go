package docker

import (
	"context"

	"github.com/moby/moby/client"
)

type DockerClient struct {
	cli *client.Client
}

func NewDockerClient() *DockerClient {
	return &DockerClient{
		cli: initClient(),
	}
}

func initClient() *client.Client {
	cli, err := client.New(client.FromEnv)
	if err != nil {
		panic(err)
	}
	return cli
}

func (dc *DockerClient) GetContainers() ([]string, error) {
	containers, err := dc.cli.ContainerList(context.Background(), client.ContainerListOptions{})
	if err != nil {
		return nil, err
	}

	var containerNames []string
	for _, container := range containers.Items {
		containerNames = append(containerNames, container.Names...)
	}
	return containerNames, nil
}

func (dc *DockerClient) GetImages() ([]string, error) {
	images, err := dc.cli.ImageList(context.Background(), client.ImageListOptions{})
	if err != nil {
		return nil, err
	}

	var imageNames []string
	for _, image := range images.Items {
		imageNames = append(imageNames, image.RepoTags...)
	}
	return imageNames, nil
}

func (dc *DockerClient) PullImage(imageName string) (client.ImagePullResponse, error) {
	response, err := dc.cli.ImagePull(context.Background(), imageName, client.ImagePullOptions{})
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (dc *DockerClient) RemoveImage(imageName string) (client.ImageRemoveResult, error) {
	result, err := dc.cli.ImageRemove(context.Background(), imageName, client.ImageRemoveOptions{})
	if err != nil {
		return client.ImageRemoveResult{}, err
	}
	return result, nil
}
