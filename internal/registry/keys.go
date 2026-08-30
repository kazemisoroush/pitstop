package registry

import "fmt"

const modelRoot = "models"

// CurrentPointerKey names the object that says which version is live.
const CurrentPointerKey = modelRoot + "/current.json"

// ModelKey names the portable model for one version.
func ModelKey(version string) string {
	return fmt.Sprintf("%s/%s/model.json", modelRoot, version)
}
