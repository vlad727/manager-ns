package rolebindings

import (
	"context"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"log"
	"strings"
)

var (
	// inside cluster client
	// creates the in-cluster config
	config, _ = rest.InClusterConfig()

	// creates the clientset
	clientset, _ = kubernetes.NewForConfig(config)
)

// CreateRolebindings function determines who creates the namespace: either the user or the service account
func CreateRolebindings(nsName, userInfo string) {

	//logging
	log.Println("Func CreateRolebindings started")
	//log.Println("1")

	// split string to slice
	parsedUser := strings.Split(userInfo, ":")

	// check user or service account
	if len(parsedUser) > 1 {
		// Handle Service Account
		createRolebindingServiceAccount(parsedUser, nsName)
	} else {
		// Handle User
		createRolebindingUser(parsedUser, nsName)
	}

}

// createRolebindingServiceAccount function create rolebinding for service account
func createRolebindingServiceAccount(parsedUser []string, nsName string) {

	// logging
	//log.Println("2")
	log.Println("Func createRolebindingServiceAccount started")
	log.Printf("Parsed user %s", parsedUser[3])

	saUser := parsedUser[3]
	saNs := parsedUser[2]

	roleBinding := rbacv1.RoleBinding{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "rbac.authorization.k8s.io/v1",
			Kind:       "RoleBinding",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: saUser + "-admin-" + nsName,
		},
		RoleRef: rbacv1.RoleRef{
			APIGroup: "rbac.authorization.k8s.io",
			Kind:     "ClusterRole",
			Name:     "admin",
		},
		Subjects: []rbacv1.Subject{{Kind: "ServiceAccount", Name: saUser, Namespace: saNs}},
	}

	_, err := clientset.RbacV1().RoleBindings(nsName).Create(context.Background(), &roleBinding, metav1.CreateOptions{})
	if err != nil {
		log.Println(err)
		log.Printf("Failed to create rolebinding for %s ", saUser)

	} else {
		log.Printf("Created RoleBinding for %s", saUser)
	}
}

// createRolebindingUser function create rolebinding for user
func createRolebindingUser(parsedUser []string, nsName string) {

	//logging
	log.Println("Func createRolebindingUser started")
	//log.Println("3")
	userName := parsedUser[0]

	// create role binding for user
	roleBinding := rbacv1.RoleBinding{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "rbac.authorization.k8s.io/v1",
			Kind:       "RoleBinding",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: userName + "-admin-" + nsName,
		},
		RoleRef: rbacv1.RoleRef{
			APIGroup: "rbac.authorization.k8s.io",
			Kind:     "ClusterRole",
			Name:     "admin",
		},
		Subjects: []rbacv1.Subject{{Kind: "User", Name: userName}},
	}

	_, err := clientset.RbacV1().RoleBindings(nsName).Create(context.Background(), &roleBinding, metav1.CreateOptions{})
	if err != nil {
		log.Println(err)
		log.Printf("Failed to create rolebinding for %s ", userName)

	} else {
		log.Printf("Created rolebinding for %s", userName)
	}

}
