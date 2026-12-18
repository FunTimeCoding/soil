package mock_client

import "context"

func (c *Client) LatestVersion(
	x context.Context,
	repository string,
	name string,
) (string, error) {
	versions, e := c.Versions(x, repository, name)

	if e != nil {
		return "", e
	}

	if len(versions) == 0 {
		return "", nil
	}

	return versions[0], nil
}
