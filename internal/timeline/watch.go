package timeline

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func WatchPods(ctx context.Context, clientset *kubernetes.Clientset) error {
	// watcher is a stream of events, channel
	watcher, err := clientset.CoreV1().Pods("").Watch(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}

	for event := range watcher.ResultChan() {
		pod, ok := event.Object.(*corev1.Pod)
		if !ok {
			continue
		}

		fmt.Printf(
			"%s\t%s\t%s/%s\n",
			time.Now().Format("2006-01-02 15:04:05"),
			event.Type,
			pod.Namespace,
			pod.Name,
		)
	}

	return nil
}
