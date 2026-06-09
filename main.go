package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/spf13/cobra"
)

func main() {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("us-west-2"))
	if err != nil {
		panic(err)
	}

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	root := &cobra.Command{Use: "awsgo"}

	root.AddCommand(&cobra.Command{
		Use:   "create-bucket [bucket-name]",
		Short: "Create a new S3 bucket",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			checkError(createBucket(s3Client, args[0]))
			fmt.Printf("Bucket %v created successfully\n", args[0])
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "list-buckets",
		Short: "List all S3 buckets",
		Run: func(cmd *cobra.Command, args []string) {
			buckets, err := listBuckets(s3Client)
			checkError(err)
			fmt.Println("Buckets:")
			for _, bucket := range buckets {
				fmt.Printf("- %v\n", *bucket.Name)
			}
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "delete-bucket [bucket-name]",
		Short: "Delete an S3 bucket",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			checkError(deleteBucket(s3Client, args[0]))
			fmt.Printf("Bucket %v deleted successfully\n", args[0])
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "upload-object [bucket-name] [object-key] [file-path]",
		Short: "Upload a file to an S3 bucket",
		Args:  cobra.ExactArgs(3),
		Run: func(cmd *cobra.Command, args []string) {
			checkError(uploadObject(s3Client, args[0], args[1], args[2]))
			fmt.Printf("Object %v uploaded to bucket %v successfully\n", args[1], args[0])
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "list-objects [bucket-name]",
		Short: "List all objects in an S3 bucket",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			objects, err := listObjects(s3Client, args[0])
			checkError(err)
			fmt.Printf("Objects in bucket %v:\n", args[0])
			for _, object := range objects {
				fmt.Printf("- %v (size: %v bytes)\n", *object.Key, *object.Size)
			}
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "download-object [bucket-name] [object-key] [file-path]",
		Short: "Download a file from an S3 bucket",
		Args:  cobra.ExactArgs(3),
		Run: func(cmd *cobra.Command, args []string) {
			checkError(downloadObject(s3Client, args[0], args[1], args[2]))
			fmt.Printf("Object %v downloaded from bucket %v successfully\n", args[1], args[0])
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "delete-object [bucket-name] [object-key]",
		Short: "Delete an object from an S3 bucket",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			checkError(deleteObject(s3Client, args[0], args[1]))
			fmt.Printf("Object %v deleted from bucket %v successfully\n", args[1], args[0])
		},
	})

	root.Execute()
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
