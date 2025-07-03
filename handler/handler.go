package handler

import (
	"context"
	"encoding/json"
	"k8s.io/api/admission/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"log"
	"manager-ns/checker"
	"net/http"
)

var (
	// inside cluster client
	// creates the in-cluster config
	config, _ = rest.InClusterConfig()

	// creates the clientset
	clientset, _ = kubernetes.NewForConfig(config)
)

// Validate function catch and  parses request to API before namespace creations
// also it check allowed to create resources in namespace
func Validate(w http.ResponseWriter, r *http.Request) {

	// logging
	log.Println("Func Validate started")

	// var arReview with struct v1beta1.AdmissionReview{}
	arReview := v1beta1.AdmissionReview{}

	// decode arReview to json and check request
	if err := json.NewDecoder(r.Body).Decode(&arReview); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	} else if arReview.Request == nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// get namespace name
	namespaceName := arReview.Request.Namespace
	log.Printf("Requested namespace is %s", namespaceName)

	// get requester name
	userInfo := arReview.Request.UserInfo.Username
	log.Printf("Requester for namespace is %s", userInfo)

	// object struct AdmissionResponse
	arReview.Response = &v1beta1.AdmissionResponse{
		UID:     arReview.Request.UID,
		Allowed: true,
	}

	nsNameDoesExist, err := clientset.CoreV1().Namespaces().Get(context.TODO(), namespaceName, metav1.GetOptions{})
	if err != nil {
		log.Printf("Error: %s ", err)
	}
	if nsNameDoesExist.Status.Phase == "Active" {
		log.Printf("Namespace %s already exist", namespaceName)
	} else {
		checker.Checker(namespaceName, userInfo)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&arReview)
}
