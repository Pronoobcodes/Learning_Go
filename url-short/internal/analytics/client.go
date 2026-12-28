package analytics

import (
	"context"

	analyticsv1 "url-shortener/gen/go/analytics/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client analyticsv1.AnalyticsServiceClient
}

func NewClient(address string) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:   conn,
		client: analyticsv1.NewAnalyticsServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) RecordClick(ctx context.Context, code string) error {
	_, err := c.client.RecordClick(ctx, &analyticsv1.RecordClickRequest{Code: code})
	return err
}

func (c *Client) GetURLStats(ctx context.Context, code string) (int64, error) {
	resp, err := c.client.GetURLStats(ctx, &analyticsv1.GetURLStatsRequest{Code: code})
	if err != nil {
		return 0, err
	}
	return resp.GetTotalClicks(), nil
}
