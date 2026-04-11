package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/PhoduCoder/k8s-timeline/internal/helpers"
	"github.com/PhoduCoder/k8s-timeline/internal/kube"
	"github.com/PhoduCoder/k8s-timeline/internal/timeline"
)

func main() {
	ctx := context.Background()

	var namespace string
	flag.StringVar(&namespace, "namespace", "demo", "namespace to filter")
	//Since it a StringVar method, it just gives us the variable by namespace simply

	var obj string
	flag.StringVar(&obj, "object", "", "Kind of k8s resource -- Use Pod, Service, ConfigMap, Deployment")
	flag.Parse()

	clientset, err := kube.NewClientset()
	if err != nil {
		log.Fatalf("client init failed: %v", err)
	}

	entries, err := timeline.Build(ctx, clientset, namespace, obj)
	if err != nil {
		log.Fatalf("build timeline failed: %v", err)
	}

	fmt.Printf("%-25s %-15s %-12s %-20s %-40s\n", "TIME", "AGE", "KIND", "NAMESPACE", "NAME")
	for _, e := range entries {
		fmt.Printf(
			"%-25s %-15s %-12s %-20s %-40s\n",
			e.Time.Format("2006-01-02 15:04:05"),
			helpers.HumanAge(e.Time),
			e.Kind,
			e.Namespace,
			e.Name,
		)
	}
}
