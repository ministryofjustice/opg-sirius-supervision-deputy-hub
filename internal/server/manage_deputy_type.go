package server

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/ministryofjustice/opg-sirius-supervision-deputy-hub/internal/sirius"
	"github.com/ministryofjustice/opg-sirius-supervision-deputy-hub/internal/util"
)

type ManageDeputyType interface {
	UpdateDeputyType(sirius.Context, int, string) error
}

type ManageDeputyTypeVars struct {
	AppVars
}

func renderTemplateForManageDeputyType(client ManageDeputyType, tmpl Template) Handler {
	return func(appVars AppVars, w http.ResponseWriter, r *http.Request) error {
		ctx := getContext(r)
		deputyId, _ := strconv.Atoi(r.PathValue("id"))

		appVars.PageName = "Manage deputy type"
		vars := ManageDeputyTypeVars{
			AppVars: appVars,
		}

		switch r.Method {
		case http.MethodGet:

			return tmpl.ExecuteTemplate(w, "page", vars)

		case http.MethodPost:
			var err error
			var deputyType = r.PostFormValue("deputy-type")

			err = client.UpdateDeputyType(ctx, deputyId, deputyType)

			if verr, ok := err.(sirius.ValidationError); ok {
				vars.Errors = util.RenameErrors(verr.Errors)
				return tmpl.ExecuteTemplate(w, "page", vars)
			}

			if err != nil {
				return err
			}

			if deputyType == "LAY" {
				//Redirect to Lay Deputy hub if they are now lay
				return Redirect(fmt.Sprintf("/lay/%d", deputyId))
			}
			return Redirect(fmt.Sprintf("/%d", deputyId))

		default:
			return StatusError(http.StatusMethodNotAllowed)
		}
	}
}
