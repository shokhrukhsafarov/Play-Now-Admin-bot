package stadium

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func (c *Complex) SetPicture(message *tgbotapi.Message) error {
	value, _ := c.cache.Get(fmt.Sprintf("%v_complex", message.Chat.ID))
	complexState := value.(*ComplexState)

	if len(complexState.Pictures) == 5 {
		return nil
	} else if len(complexState.Pictures) == 0 {
		c.upload(message, complexState)
		return c.checkState(message)
	}
	go c.upload(message, complexState)
	return nil
}

func (c *Complex) upload(message *tgbotapi.Message, complexState *ComplexState) {
	photo := (message.Photo)[len(message.Photo)-1]
	url, err := c.bot.GetFileDirectURL(photo.FileID)
	if err != nil {
		return
	}

	response, err := http.Get(url)
	if err != nil {
		return
	}

	fileName := fmt.Sprintf("%v", uuid.New())

	out, err := os.Create(fileName)
	if err != nil {
		return
	}

	_, err = io.Copy(out, response.Body)
	if err != nil {
		return
	}

	var (
		endpoint  = os.Getenv("S3_ENDPOINT")
		accessKey = os.Getenv("S3_ACCESS_KEY")
		secretKey = os.Getenv("S3_SECRET_KEY")
		bucket    = os.Getenv("S3_BUCKET")
	)

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: true,
	})
	if err != nil {
		return
	}

	contentType := "image/jpg"

	_, err = minioClient.FPutObject(context.Background(), bucket, fileName, fileName, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return
	}

	err = os.Remove(fileName)
	if err != nil {
		return
	}

	pictureUrl := fmt.Sprintf("https://%v/%v/%v", endpoint, bucket, fileName)

	complexState.Pictures = append(complexState.Pictures, pictureUrl)
}
