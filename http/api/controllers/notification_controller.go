package controllers

import (
	"context"
	"fmt"

	pb "github.com/berrybytes/01cloud-support/pkg/proto/notification"
	"google.golang.org/grpc"
)

func PublishNotificationBase(conn *grpc.ClientConn, data *pb.Notification) (*pb.Notification, error) {
	mes := &pb.Message{}
	data.ToGrpc(mes)
	c := pb.NewNotificationClient(conn)

	gr, err := c.Publish(context.Background(), &pb.PostRequest{Message: mes})
	if err != nil {
		fmt.Println("error", err)
		return data, err
	}
	res := &pb.Notification{}
	res.ToGrpc(gr.GetMessage())
	return res, nil
}
