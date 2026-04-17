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

	var since string
	flag.StringVar(&since, "since", "", "show only entries newer than this duration, e.g. 10m, 1h, 24h, 96h")

	var watch bool
	flag.BoolVar(&watch, "watch", false, "To enable streaming or not ")
	flag.Parse()

	opts := timeline.FilterOptions{
		Namespace: namespace,
		Kind:      obj,
		Since:     since,
		Watch:     watch,
	}

	clientset, err := kube.NewClientset()
	if err != nil {
		log.Fatalf("client init failed: %v", err)
	}

	if opts.Watch == true {
		if err := timeline.WatchPods(ctx, clientset); err != nil {
			return
		}
	}

	entries, err := timeline.Build(ctx, clientset, opts)
	if err != nil {
		log.Fatalf("build timeline failed: %v", err)
	}

	for _, e := range entries {
		if e.Kind == opts.Kind {
			fmt.Printf("%-20s %-10s %-12s %-15s %-25s %-15s %-20s %s\n",
				e.Time.Format("2006-01-02 15:04:05"),
				helpers.HumanAge(e.Time),
				e.Kind,
				e.Namespace,
				e.Name,
				e.EventType,
				e.Reason,
				e.Message,
			)
		} else {
			fmt.Printf("%-20s %-10s %-12s %-15s %-25s\n",
				e.Time.Format("2006-01-02 15:04:05"),
				helpers.HumanAge(e.Time),
				e.Kind,
				e.Namespace,
				e.Name,
			)
		}
	}
}
