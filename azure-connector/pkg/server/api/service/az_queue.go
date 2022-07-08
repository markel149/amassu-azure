package service

import (
	"context"
	b64 "encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/Azure/azure-storage-queue-go/azqueue"
	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/go-kit/kit/log/level"
	uuid "github.com/satori/go.uuid"
)

func accountInfo() (string, string) {
	return "lamassustoreacc", "kL57+xtfmFS4okt50VZ7FyzfeUb0FjCM+Kp5TiMe6Rjhg4G2dLaxywTXyCQLmndZXd2+dBClBMy2qBsLITjcRA=="
}

func SendStorageQueueMessage(azureService *azureServiceContext, event cloudevents.Event) error {

	if event.Type() == "" {
		return errors.New("missing event type")
	}

	if event.ID() == "" {
		event.SetID(uuid.NewV4().String())
	}

	if event.Time().String() == "" {
		event.SetTime(time.Now())
	}

	if event.Source() == "" {
		//		event.SetSource("lamassu/azure-connector/" + azureServiceContext.id)
	}

	if event.SpecVersion() == "" {
		event.SetSpecVersion("1.0")
	}

	eventBytes, err := json.Marshal(event)

	if err != nil {
		level.Error(azureService.logger).Log("err", err, "msg", "Got an error marshalling the event.")
	}

	accountName, accountKey := accountInfo()

	credential, err := azqueue.NewSharedKeyCredential(accountName, accountKey)
	if err != nil {
		level.Error(azureService.logger).Log("err", err, "msg", "Got an error configuring account credentials.")
	}

	p := azqueue.NewPipeline(credential, azqueue.PipelineOptions{})
	u, _ := url.Parse(fmt.Sprintf("https://%s.queue.core.windows.net", accountName))
	serviceURL := azqueue.NewServiceURL(*u, p)
	ctx := context.TODO()
	queueURL := serviceURL.NewQueueURL("lamassu-command")
	messagesURL := queueURL.NewMessagesURL()

	// Enqueue an storage queue message
	_, err = messagesURL.Enqueue(ctx, b64.StdEncoding.EncodeToString(eventBytes), time.Second*0, 5*time.Minute)
	if err != nil {
		level.Error(azureService.logger).Log("err", err, "msg", "Got an error sending message to queue.")
	}

	return err

}

// // AWS SDK send message to SQS
// func SendSQSMessage(azureService *azureService, event cloudevents.Event) error {

// 	if event.Type() == "" {
// 		return errors.New("missing event type")
// 	}

// 	if event.ID() == "" {
// 		event.SetID(uuid.NewV4().String())
// 	}

// 	if event.Time().String() == "" {
// 		event.SetTime(time.Now())
// 	}

// 	if event.Source() == "" {
// 		event.SetSource("lamassu/azure-connector/" + azureService.ID)
// 	}

// 	if event.SpecVersion() == "" {
// 		event.SetSpecVersion("1.0")
// 	}

// 	eventBytes, err := json.Marshal(event)
// 	if err != nil {
// 		level.Error(azureService.logger).Log("err", err, "msg", "Error while serializing event")
// 		return err
// 	}

// 	sess := session.Must(session.NewSessionWithOptions(session.Options{
// 		SharedConfigState: session.SharedConfigEnable,
// 	}))

// 	result, err := GetSQSQueueURL(sess, awsService.SqsQueueName)
// 	if err != nil {
// 		level.Error(awsService.logger).Log("err", err, "msg", "Got an error getting the queue URL")
// 		return err
// 	}

// 	// Getting SQS Queue URL
// 	queueURL := result.QueueUrl

// 	level.Info(awsService.logger).Log("err", err, "msg", "Sending message type="+event.Type()+" id="+event.ID()+" queue="+*queueURL)

// 	sqsClient := sqs.New(sess)
// 	_, err = sqsClient.SendMessage(&sqs.SendMessageInput{
// 		QueueUrl:    queueURL,
// 		MessageBody: aws.String(string(eventBytes)),
// 		// MessageAttributes: map[string]*sqs.MessageAttributeValue{
// 		// 	attr: &sqs.MessageAttributeValue{
// 		// 		DataType:    aws.String("String"),
// 		// 		StringValue: aws.String(attr),
// 		// 	}},
// 	})

// 	if err != nil {
// 		level.Info(awsService.logger).Log("err", err, "msg", "Error while sending message type="+event.Type()+" id="+event.ID())
// 		return err
// 	}
// 	return err
// }

// // AWS SDK send message to SQS
// func SendSQSMessage(awsService *awsService, event cloudevents.Event) error {

// 	if event.Type() == "" {
// 		return errors.New("missing event type")
// 	}

// 	if event.ID() == "" {
// 		event.SetID(uuid.NewV4().String())
// 	}

// 	if event.Time().String() == "" {
// 		event.SetTime(time.Now())
// 	}

// 	if event.Source() == "" {
// 		event.SetSource("lamassu/azure-connector/" + awsService.ID)
// 	}

// 	if event.SpecVersion() == "" {
// 		event.SetSpecVersion("1.0")
// 	}

// 	eventBytes, err := json.Marshal(event)
// 	if err != nil {
// 		level.Error(awsService.logger).Log("err", err, "msg", "Error while serializing event")
// 		return err
// 	}

// 	sess := session.Must(session.NewSessionWithOptions(session.Options{
// 		SharedConfigState: session.SharedConfigEnable,
// 	}))

// 	result, err := GetSQSQueueURL(sess, awsService.SqsQueueName)
// 	if err != nil {
// 		level.Error(awsService.logger).Log("err", err, "msg", "Got an error getting the queue URL")
// 		return err
// 	}

// 	// Getting SQS Queue URL
// 	queueURL := result.QueueUrl

// 	level.Info(awsService.logger).Log("err", err, "msg", "Sending message type="+event.Type()+" id="+event.ID()+" queue="+*queueURL)

// 	sqsClient := sqs.New(sess)
// 	_, err = sqsClient.SendMessage(&sqs.SendMessageInput{
// 		QueueUrl:    queueURL,
// 		MessageBody: aws.String(string(eventBytes)),
// 		// MessageAttributes: map[string]*sqs.MessageAttributeValue{
// 		// 	attr: &sqs.MessageAttributeValue{
// 		// 		DataType:    aws.String("String"),
// 		// 		StringValue: aws.String(attr),
// 		// 	}},
// 	})

// 	if err != nil {
// 		level.Info(awsService.logger).Log("err", err, "msg", "Error while sending message type="+event.Type()+" id="+event.ID())
// 		return err
// 	}
// 	return err
// }

// // AWS SDK get SQS Queue URL
// func GetSQSQueueURL(sess *session.Session, queue string) (*sqs.GetQueueUrlOutput, error) {
// 	sqsClient := sqs.New(sess)

// 	result, err := sqsClient.GetQueueUrl(&sqs.GetQueueUrlInput{
// 		QueueName: &queue,
// 	})
// 	if err != nil {
// 		return nil, err
// 	}

// 	return result, nil
// }
