package annotation

import (
	"encoding/json"
	"golang.org/x/net/context"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"log"
)

var (
	// inside cluster client
	// creates the in-cluster config
	config, _ = rest.InClusterConfig()

	// creates the clientset
	clientset, _ = kubernetes.NewForConfig(config)
)

// structs for json
type Main struct {
	Metadata Annotations `json:"metadata"`
}
type Annotations struct {
	Annotations Requester `json:"annotations"`
}
type Requester struct {
	Requester string `json:"requester"`
}

func SetAnnotation(reqname, nsName string) {

	//logging
	log.Println("Func SetAnnotation started ")

	// generate json for setAnnotation
	setAnnotation := Main{
		Metadata: Annotations{
			Requester{reqname},
		},
	}

	// logging
	//log.Println(setAnnotation)

	// marshal var setAnnotation to json
	bytes, _ := json.Marshal(setAnnotation)

	// set annotation by clientgo
	_, err := clientset.CoreV1().Namespaces().Patch(context.TODO(), nsName, types.MergePatchType, bytes, metav1.PatchOptions{})
	if err != nil {
		log.Printf("Failed to set annotation for %s", nsName)
		log.Println(err)
	} else {
		log.Printf("Namespace has been annotated with %s", string(bytes))
	}

}

/*
Note:
that type used MergePatchType (allow to add new piece of json)

	apiVersion: v1
	kind: Namespace
	metadata:
	  annotations:
	    requester: admin
//https://stackoverflow.com/questions/69125257/golang-kubernetes-client-patching-an-existing-resource-with-a-label <<< diff merge and json
*/
