package checker

import (
	"context"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/utils/strings/slices"
	"log"
	"manager-ns/annotation"
	"manager-ns/quotalimits"
	"manager-ns/rolebindings"
	"os"
	"strings"
	"time"
)

var (
	// inside cluster client
	// creates the in-cluster config
	config, _ = rest.InClusterConfig()

	// creates the clientset
	clientset, _ = kubernetes.NewForConfig(config)
)

func Checker(namespaceName string, userInfo string) {

	// check username and namespace
	resultCheckUser := checkUser(userInfo)
	resultCheckNamespace := checkNamespace(namespaceName)

	if resultCheckUser || resultCheckNamespace {
		/*
			a := true
			b := false
			result := a && b // false
			result = a || b  // true
			result = !a      // false
		*/
		log.Printf("Forbidden to create Rolebinding ...")
		log.Printf("Forbidden to create ResourceQuota ...")
		log.Printf("Forbidden to create LimitRange ...")
		// Anonymous function need to finish work before namespace is ready
		// if we will be wait namespace creations in function Validate we will get error for namespace creation
		go func() {
			if waitForNamespaceReady(namespaceName) {
				// wait till namespace is ready
				time.Sleep(time.Second * 2)
				// set annotation for namespace
				annotation.SetAnnotation(userInfo, namespaceName)
			}
		}()

	} else {
		// Anonymous function need to finish work before namespace is ready
		// if we will be wait namespace creations in function Validate we will get error for namespace creation
		go func() {
			if waitForNamespaceReady(namespaceName) {
				// wait till namespace is ready
				time.Sleep(time.Second * 2)
				// create rolebindings for namespace
				rolebindings.CreateRolebindings(namespaceName, userInfo)
				// create resource quota and limit range for namespace
				quotalimits.QuotaLimits(namespaceName)
				// set annotation for namespace
				annotation.SetAnnotation(userInfo, namespaceName)
			}
		}()
	}

}

// func checkUser check allowed to create resources in namespace for this user
func checkUser(userInfo string) bool {

	log.Printf("Checking user %s ...", userInfo)

	bytesOfUserFromConfigMap, err := os.ReadFile("/files/user.yaml")
	if err != nil {
		log.Printf("Failed to read users from ConfigMap")
	}
	// split string to slice from ConfigMap
	parsedUsers := string(bytesOfUserFromConfigMap)
	parsedUsersSlice := strings.Split(parsedUsers, "\n")
	log.Printf("Parsed user from request %v \n", parsedUsersSlice)

	// split string to slice from request
	//parsedUser := strings.Split(userInfo, ":")

	// check user or service account
	if slices.Contains(parsedUsersSlice, userInfo) {
		log.Printf("User %s is forbidden to create limits, quotas etc.\n", userInfo)
		return true
	} else {
		return false
	}
}

// checkNamespace function get configmap with namespace list for this list not allowed to create quota and limits
func checkNamespace(namespaceName string) bool {

	// logging
	log.Println("Func getNamespaceList started")

	// get list namespaces from configmap
	exceptionNs, err := os.ReadFile("/files/_namespacelist")
	if err != nil {
		log.Printf("File not found: %s", err)
	}

	// convert it to string
	namespaceToString := string(exceptionNs)

	// convert to slice
	sliceNamespaces := strings.Split(namespaceToString, "\n")

	// Check namespace, is forbidden to create resource quota and limit range?
	if slices.Contains(sliceNamespaces, namespaceName) {
		return true
	} else {
		return false
	}

}

func waitForNamespaceReady(namespaceName string) bool {

	maxAttempts := 5
	for i := 0; i < maxAttempts; i++ {
		ns, err := clientset.CoreV1().Namespaces().Get(context.TODO(), namespaceName, metav1.GetOptions{})
		if err != nil {
			log.Printf("Error: %s ", err)
		}

		if ns.Status.Phase == "Active" {
			log.Printf("Namespace %s is ready!", namespaceName)
			return true
		}
		log.Printf("Namespace %s is not ready!", namespaceName)
		// pause between checks attempts
		time.Sleep(time.Second * 1)
	}
	log.Printf("Namespace %s not found after %d attempts.", namespaceName, maxAttempts)
	return false
}
