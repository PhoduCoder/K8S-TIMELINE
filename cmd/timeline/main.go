package main

import (
	"context"
	"fmt"
	"log"

	"github.com/PhoduCoder/k8s-timeline/internal/kube"
	"github.com/PhoduCoder/k8s-timeline/internal/timeline"
)

func main() {
	ctx := context.Background()

	clientset, err := kube.NewClientset()
	if err != nil {
		log.Fatalf("client init failed: %v", err)
	}

	entries, err := timeline.Build(ctx, clientset)
	if err != nil {
		log.Fatalf("build timeline failed: %v", err)
	}

	for _, e := range entries {
		fmt.Printf("%s\t%s\t%s\t%s\n",
			e.Time.Format("2006-01-02T15:04:05Z07:00"),
			e.Kind,
			e.Namespace,
			e.Name,
		)
	}
}
