package notifications

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"

	pb "github.com/berrybytes/01cloud-support/pkg/proto/notification"
)

func PublishNotificationBase(conn grpc.ClientConnInterface, data *pb.Notification) (*pb.Notification, error) {
	mes := &pb.Message{}
	data.ToGrpc(mes)
	c := pb.NewNotificationClient(conn.(*grpc.ClientConn))

	gr, err := c.Publish(context.Background(), &pb.PostRequest{Message: mes})
	if err != nil {
		fmt.Println("error", err)
		return data, err
	}
	res := &pb.Notification{}
	res.ToGrpc(gr.GetMessage())
	return res, nil
}

func Notify(conn grpc.ClientConnInterface, info *pb.BasicInfoNotification, action, body, types string, triggeredBy, scopeID int64) {
	_, err := PublishNotificationBase(conn, &pb.Notification{
		ApplicationName:         info.ApplicationName,
		ApplicationID:           info.ApplicationID,
		EnvironmentName:         info.EnvironmentName,
		EnvironmentID:           info.EnvironmentID,
		EnvironmentResourceName: info.EnvironmentResourceName,
		EnvironmentResourceID:   info.EnvironmentResourceID,
		OrganizationName:        info.OrganizationName,
		OrganizationID:          info.OrganizationID,
		TriggeredBy:             triggeredBy,
		User:                    info.User,
		Scope:                   "support",
		ScopeID:                 scopeID,
		Action:                  action,
		Type:                    types,
		Body:                    body,
		SendBy:                  "support-api",
	})
	if err != nil {
		fmt.Println(err)
	}
}

func NotifyEmail(conn grpc.ClientConnInterface, data *pb.SendEmailMessage) {
	var err error
	mes := &pb.EmailMessage{}
	data.ToGrpc(mes)
	c := pb.NewNotificationClient(conn.(*grpc.ClientConn))

	_, err = c.SendEmail(context.Background(), &pb.SendEmailRequest{Message: mes})
	if err != nil {
		logrus.Error(err)
	}
}
