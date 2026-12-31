package application

import (
	"testing"

	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.dev/sdk/models"
)

func TestPushRemote(t *testing.T) {
	sshURL := "git+ssh://git@git.example.local:2223/app_1.git"
	httpURL := "https://git.example.local:2443/app_1.git"

	for name, tc := range map[string]struct {
		httpURL *string
		want    string
	}{
		// the SSH port is not the HTTPS one: only the API knows the remote
		"http url from the API": {httpURL: &httpURL, want: httpURL},
		"no http url":           {want: "https://git@git.example.local:2223/app_1.git"},
		"empty http url":        {httpURL: pkg.Ptr(""), want: "https://git@git.example.local:2223/app_1.git"},
	} {
		t.Run(name, func(t *testing.T) {
			app := &models.ApplicationView{DeployURL: &sshURL}
			app.Deployment.HTTPURL = tc.httpURL

			if got := pushRemote(app); got != tc.want {
				t.Errorf("pushRemote() = %q, want %q", got, tc.want)
			}
		})
	}
}

// a Create pushes from the plan, after FromApp mapped the created application
func TestRuntimeFromApp_KeepsPushRemote(t *testing.T) {
	app := &models.ApplicationView{DeployURL: pkg.Ptr("git+ssh://git@git.example.local:2223/app_1.git")}
	app.Deployment.HTTPURL = pkg.Ptr("https://git.example.local:2443/app_1.git")

	runtime := &Runtime{}
	runtime.FromApp(t.Context(), &CreateRes{Application: *app}, nil)

	if runtime.pushURL != "https://git.example.local:2443/app_1.git" {
		t.Errorf("pushURL = %q, want the API's httpUrl", runtime.pushURL)
	}
}
