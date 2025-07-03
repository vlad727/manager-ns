package quotalimits

import (
	"fmt"
	"golang.org/x/net/context"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"log"
	"os"
	"sigs.k8s.io/yaml"
)

var (
	// inside cluster client
	// creates the in-cluster config
	config, _ = rest.InClusterConfig()

	// creates the clientset
	clientset, _ = kubernetes.NewForConfig(config)
)

func QuotaLimits(nsName string) {

	//logging
	log.Println("Func QuotaLimits started")
	//log.Println("4")

	err := createResourceQuota(nsName)
	if err != nil {
		log.Printf("Failed to create ResourceQuota for %s: %v", nsName, err)
		return
	}
	err = createLimitRange(nsName)
	if err != nil {
		log.Printf("Failed to create LimitRange for %s: %v", nsName, err)
		return
	}

}

// createResourceQuota function will create resource quota for new namespace
func createResourceQuota(nsName string) error {

	//logging
	log.Println("Func createResourceQuota started")
	//log.Println("5")
	quotaDataBytes, err := os.ReadFile("/files/_resourcequota.yaml")
	if err != nil {
		log.Printf("Error reading quota file: %v", err)
	}
	// get yaml and convert it to  v1.ResourceQuota
	// to provide it import "k8s.io/apimachinery/pkg/util/yaml"
	quotaData := &v1.ResourceQuota{}
	err = yaml.Unmarshal(quotaDataBytes, quotaData)
	if err != nil {
		log.Printf("Error unmarshalling quota file: %v", err)
	}

	// create quota for new namespaces
	_, err = clientset.CoreV1().ResourceQuotas(nsName).Create(context.TODO(), quotaData, metav1.CreateOptions{})
	if err != nil {
		log.Println(err)
		log.Printf("Failed to create ResourceQuota for %s ", nsName)

	} else {
		log.Printf("Created ResourceQuota for %s", nsName)
	}
	if err != nil {
		return fmt.Errorf("Failed to create ResourceQuota for %s: %w", nsName, err)
	}
	return nil

}

// createLimitRange function will create limit range for new namespace
func createLimitRange(nsName string) error {

	//logging
	log.Println("Func createLimitRange started")
	//log.Println("6")

	limitsDataBytes, err := os.ReadFile("/files/_limitrange.yaml")
	if err != nil {
		log.Printf("Error reading quota file: %v", err)
	}
	// get yaml and convert it to  v1.ResourceQuota
	// to provide it import "k8s.io/apimachinery/pkg/util/yaml"
	limitRange := &v1.LimitRange{}
	err = yaml.Unmarshal(limitsDataBytes, limitRange)
	if err != nil {
		log.Printf("Error unmarshalling quota file: %v", err)
	}

	// create quota for new namespaces
	_, err = clientset.CoreV1().LimitRanges(nsName).Create(context.TODO(), limitRange, metav1.CreateOptions{})
	if err != nil {
		log.Println(err)
		log.Printf("Failed to create LimitRange for %s ", nsName)

	} else {
		log.Printf("Created LimitRange for %s", nsName)
	}
	return nil
}

/* DEPRECATED
// nad client
cfg, err := clientcmd.BuildConfigFromFlags("", os.Getenv("KUBECONFIG"))
if err != nil {
	log.Printf("Error building kubeconfig: %v", err)
}

nadClient, err := clientsetnad.NewForConfig(cfg)
if err != nil {
	log.Printf("Error building example clientset: %v", err)
}

nad := &nadv1.NetworkAttachmentDefinition{
	TypeMeta: metav1.TypeMeta{
		APIVersion: "k8s.cni.cncf.io/v1",
		Kind:       "NetworkAttachmentDefinition",
	},
	ObjectMeta: metav1.ObjectMeta{
		Name: "istio-cni",
	},
}
_, err = nadClient.K8sCniCncfIoV1().NetworkAttachmentDefinitions(nsName).Create(context.Background(), nad, metav1.CreateOptions{})
if err != nil {
	log.Println("Cluster is k8s not OpenShift no need to create NetworkAttachmentDefinition ")
	log.Printf("Error %s", err)
} else {
	log.Printf("Created NetworkAttachmentDefinition for %s", nsName)
}

*/
