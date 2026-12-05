package kernel

const authObjectName = "swhurl-auth"

// authConfigMapFor is the platform's verification facts in the callee's own namespace.
func authConfigMapFor(namespace string, auth Auth) manifest {
	return manifest{"apiVersion": "v1", "kind": "ConfigMap",
		"metadata": metadata(authObjectName, namespace),
		"data":     manifest{"SWHURL_AUTH_ISSUER": auth.Issuer, "SWHURL_AUTH_KEYS": auth.Keys}}
}
