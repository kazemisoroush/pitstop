package objectstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/kazemisoroush/pitstop/internal/config"
)

const deleteBatchSize = 1000

// S3Store talks to the Ceph object gateway over the S3 API.
type S3Store struct {
	client *s3.Client
	bucket string
}

// NewS3Store builds a store pointed at the configured object gateway.
func NewS3Store(ctx context.Context, configuration config.ObjectStoreConfig) (*S3Store, error) {
	loaded, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(configuration.Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			configuration.AccessKeyIdentifier,
			configuration.SecretAccessKey,
			"",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("load aws configuration: %w", err)
	}

	client := s3.NewFromConfig(loaded, func(options *s3.Options) {
		options.UsePathStyle = configuration.UsePathStyle
		if configuration.Endpoint != "" {
			options.BaseEndpoint = aws.String(configuration.Endpoint)
		}
	})

	return &S3Store{client: client, bucket: configuration.Bucket}, nil
}

// EnsureBucket creates the bucket when it is missing.
func (store *S3Store) EnsureBucket(ctx context.Context) error {
	_, err := store.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(store.bucket)})
	if err == nil {
		return nil
	}

	_, err = store.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(store.bucket)})
	if err != nil {
		var alreadyOwned *types.BucketAlreadyOwnedByYou
		if errors.As(err, &alreadyOwned) {
			return nil
		}

		var alreadyExists *types.BucketAlreadyExists
		if errors.As(err, &alreadyExists) {
			return nil
		}

		return fmt.Errorf("create bucket %q: %w", store.bucket, err)
	}

	return nil
}

// Put writes the body at the key, replacing anything already there.
func (store *S3Store) Put(ctx context.Context, key string, body []byte, contentType string) error {
	if key == "" {
		return fmt.Errorf("put object: %w", ErrEmptyKey)
	}

	_, err := store.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(store.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(body),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(int64(len(body))),
	})
	if err != nil {
		return fmt.Errorf("put object %q: %w", key, err)
	}

	return nil
}

// Get opens the object at the key, and the caller closes it.
func (store *S3Store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	if key == "" {
		return nil, fmt.Errorf("get object: %w", ErrEmptyKey)
	}

	output, err := store.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(store.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var missing *types.NoSuchKey
		if errors.As(err, &missing) {
			return nil, fmt.Errorf("get object %q: %w", key, ErrObjectNotFound)
		}

		return nil, fmt.Errorf("get object %q: %w", key, err)
	}

	return output.Body, nil
}

// List returns every object under the prefix, following pagination to the end.
func (store *S3Store) List(ctx context.Context, prefix string) ([]ObjectInfo, error) {
	paginator := s3.NewListObjectsV2Paginator(store.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(store.bucket),
		Prefix: aws.String(prefix),
	})

	infos := make([]ObjectInfo, 0)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list objects under %q: %w", prefix, err)
		}

		for _, object := range page.Contents {
			infos = append(infos, ObjectInfo{
				Key:          aws.ToString(object.Key),
				SizeBytes:    aws.ToInt64(object.Size),
				LastModified: aws.ToTime(object.LastModified),
				ETag:         aws.ToString(object.ETag),
			})
		}
	}

	return infos, nil
}

// Delete removes every listed key, in batches the gateway accepts.
func (store *S3Store) Delete(ctx context.Context, keys []string) error {
	for start := 0; start < len(keys); start += deleteBatchSize {
		end := min(start+deleteBatchSize, len(keys))

		identifiers := make([]types.ObjectIdentifier, 0, end-start)
		for _, key := range keys[start:end] {
			identifiers = append(identifiers, types.ObjectIdentifier{Key: aws.String(key)})
		}

		_, err := store.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(store.bucket),
			Delete: &types.Delete{Objects: identifiers, Quiet: aws.Bool(true)},
		})
		if err != nil {
			return fmt.Errorf("delete %d objects: %w", end-start, err)
		}
	}

	return nil
}
