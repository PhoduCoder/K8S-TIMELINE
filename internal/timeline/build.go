package timeline

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/PhoduCoder/k8s-timeline/internal/helpers"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func Build(ctx context.Context, clientset *kubernetes.Clientset, opts FilterOptions) ([]Entry, error) {
	var out []Entry

	if err := addNamespaces(ctx, clientset, &out); err != nil {
		return nil, err
	}
	if err := addPods(ctx, clientset, &out); err != nil {
		return nil, err
	}
	if err := addDeployments(ctx, clientset, &out); err != nil {
		return nil, err
	}
	if err := addServices(ctx, clientset, &out); err != nil {
		return nil, err
	}
	if err := addConfigMap(ctx, clientset, &out); err != nil {
		return nil, err
	}
	if err := addEvents(ctx, clientset, &out); err != nil {
		return nil, err
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Time.Before(out[j].Time)
	})

	//If namespace was passed, then we take the output and
	//check output for objects with filtered list and then pass
	// them only by updating the new out as filtered
	if opts.Namespace != "" {
		var filtered []Entry
		for _, e := range out {
			if e.Namespace == opts.Namespace {
				filtered = append(filtered, e)
			}
		}
		out = filtered
	}

	if opts.Kind != "" {
		var filtered_kind []Entry
		for _, e := range out {
			if e.Kind == opts.Kind {
				filtered_kind = append(filtered_kind, e)
			}
		}
		out = filtered_kind
	}

	if opts.Since != "" {
		cutoff, err := helpers.CutoffFromSince(opts.Since)
		if err != nil {
			return nil, fmt.Errorf("invalid since value %q: %w", opts.Since, err)
		}

		var filteredSince []Entry
		for _, e := range out {
			if e.Time.After(cutoff) {
				filteredSince = append(filteredSince, e)
			}
		}
		out = filteredSince
	}

	return out, nil
}

func addConfigMap(ctx context.Context, clientset *kubernetes.Clientset, out *[]Entry) error {
	list, err := clientset.CoreV1().ConfigMaps("").List(ctx, metav1ListOptions())
	if err != nil {
		return fmt.Errorf("list configmaps encountered error: %w", err)
	}

	for _, cm := range list.Items {
		*out = append(*out, fromConfigmap(cm))
	}
	return nil
}

func addNamespaces(ctx context.Context, clientset *kubernetes.Clientset, out *[]Entry) error {
	list, err := clientset.CoreV1().Namespaces().List(ctx, metav1ListOptions())
	if err != nil {
		return fmt.Errorf("list namespaces: %w", err)
	}

	for _, ns := range list.Items {
		*out = append(*out, fromNamespace(ns))
	}
	return nil
}

func addPods(ctx context.Context, clientset *kubernetes.Clientset, out *[]Entry) error {
	list, err := clientset.CoreV1().Pods("").List(ctx, metav1ListOptions())
	if err != nil {
		return fmt.Errorf("list pods: %w", err)
	}

	for _, pod := range list.Items {
		*out = append(*out, fromPod(pod))
	}
	return nil
}

func addDeployments(ctx context.Context, clientset *kubernetes.Clientset, out *[]Entry) error {
	list, err := clientset.AppsV1().Deployments("").List(ctx, metav1ListOptions())
	if err != nil {
		return fmt.Errorf("list deployments: %w", err)
	}

	for _, d := range list.Items {
		*out = append(*out, fromDeployment(d))
	}
	return nil
}

func addServices(ctx context.Context, clientset *kubernetes.Clientset, out *[]Entry) error {
	list, err := clientset.CoreV1().Services("").List(ctx, metav1ListOptions())
	if err != nil {
		return fmt.Errorf("list services: %w", err)
	}

	for _, s := range list.Items {
		*out = append(*out, fromService(s))
	}
	return nil
}

func addEvents(ctx context.Context, clientset *kubernetes.Clientset, out *[]Entry) error {
	list, err := clientset.CoreV1().Events("").List(ctx, metav1ListOptions())
	if err != nil {
		return fmt.Errorf("list events: %w", err)
	}

	for _, e := range list.Items {
		//Avoid junk/system events
		if e.InvolvedObject.Name == "" {
			continue
		}
		*out = append(*out, fromEvent(e))
	}

	return nil
}

func WatchPods(ctx context.Context, clientset *kubernetes.Clientset) error {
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

func fromEvent(e corev1.Event) Entry {
	return Entry{
		Time:         e.CreationTimestamp.Time,
		Kind:         "Event",
		Namespace:    e.Namespace,
		Name:         fmt.Sprintf("%s/%s", e.InvolvedObject.Kind, e.InvolvedObject.Name),
		EventType:    e.Type,
		Reason:       e.Reason,
		Message:      e.Message,
		InvolvedKind: e.InvolvedObject.Kind,
	}
}

func fromNamespace(ns corev1.Namespace) Entry {
	return Entry{
		Time:      ns.CreationTimestamp.Time,
		Kind:      "Namespace",
		Namespace: ns.Name,
		Name:      ns.Name,
	}
}

func fromPod(pod corev1.Pod) Entry {
	return Entry{
		Time:      pod.CreationTimestamp.Time,
		Kind:      "Pod",
		Namespace: pod.Namespace,
		Name:      pod.Name,
	}
}

func fromDeployment(d appsv1.Deployment) Entry {
	return Entry{
		Time:      d.CreationTimestamp.Time,
		Kind:      "Deployment",
		Namespace: d.Namespace,
		Name:      d.Name,
	}
}

func fromService(s corev1.Service) Entry {
	return Entry{
		Time:      s.CreationTimestamp.Time,
		Kind:      "Service",
		Namespace: s.Namespace,
		Name:      s.Name,
	}
}

func fromConfigmap(cm corev1.ConfigMap) Entry {
	return Entry{
		Time:      cm.CreationTimestamp.Time,
		Kind:      "ConfigMap",
		Namespace: cm.Namespace,
		Name:      cm.Name,
	}
}

func metav1ListOptions() metav1.ListOptions {
	return metav1.ListOptions{}
}
