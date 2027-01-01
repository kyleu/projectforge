package cproject

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/pkg/errors"

	"projectforge.dev/projectforge/app"
	"projectforge.dev/projectforge/app/controller"
	"projectforge.dev/projectforge/app/controller/cutil"
	"projectforge.dev/projectforge/app/lib/filesystem"
	"projectforge.dev/projectforge/app/project"
	"projectforge.dev/projectforge/app/project/svg"
	"projectforge.dev/projectforge/app/util"
	"projectforge.dev/projectforge/views/vsvg"
)

const appString, svgLink, svgPath = "app", "SVG||/svg/", "/svg/"

func SVGList(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.list", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		prj, err := GetProject(r, as)
		if err != nil {
			return "", err
		}
		pfs, err := as.Services.Projects.GetFilesystem(prj)
		if err != nil {
			return "", err
		}
		icons, contents, err := svg.Contents(prj, pfs, ps.Logger)
		if err != nil {
			return "", errors.Wrap(err, "unable to list project SVGs")
		}

		page := &vsvg.List{Project: prj, Keys: icons, Contents: contents}
		if prj.Build != nil && prj.Build.IOS && pfs.Exists(svg.IOSIconPath) {
			b, err := pfs.ReadFile(svg.IOSIconPath)
			if err != nil {
				return "", errors.Wrap(err, "unable to read iOS app icon")
			}
			page.IOSIcon = base64.StdEncoding.EncodeToString(b)
		}
		ps.SetTitleAndData("SVG Tools", icons)
		return controller.Render(r, as, page, ps, "projects", prj.Key, svgBC(prj))
	})
}

func SVGDetail(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.detail", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		prj, fs, key, err := prjAndIcon(r, as)
		if err != nil {
			return "", err
		}
		content, err := svg.Content(prj, fs, key)
		if err != nil {
			return "", errors.Wrap(err, "unable to read SVG ["+key+"]")
		}
		x := &svg.SVG{Key: key, Markup: content}
		ps.SetTitleAndData("SVG ["+key+"]", x)
		return controller.Render(r, as, &vsvg.View{Project: prj, SVG: x}, ps, "projects", prj.Key, svgBC(prj), key)
	})
}

func svgBC(prj *project.Project) string {
	return svgLink + prj.Key + "**" + "icons"
}

func SVGBuild(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.build", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		prj, err := GetProject(r, as)
		if err != nil {
			return "", err
		}
		pfs, err := as.Services.Projects.GetFilesystem(prj)
		if err != nil {
			return "", err
		}
		count, err := svg.Build(pfs, prj, ps.Logger)
		if err != nil {
			return "", err
		}
		msg := fmt.Sprintf("Parsed [%d] SVG files", count)
		return controller.FlashAndRedir(true, msg, svgPath+prj.Key, ps)
	})
}

func SVGAddContent(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.add.content", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		frm, err := cutil.ParseForm(r, ps.RequestBody)
		if err != nil {
			return "", err
		}
		prj, err := GetProject(r, as)
		if err != nil {
			return "", err
		}
		pfs, err := as.Services.Projects.GetFilesystem(prj)
		if err != nil {
			return "", err
		}
		tgt := frm.GetStringOpt("tgt")
		content := frm.GetStringOpt("content")
		u := frm.GetStringOpt("url")
		x, err := svg.AddContentToProject(prj.Key, pfs, tgt, content, u)
		if err != nil {
			return "", err
		}
		_, err = svg.Build(pfs, prj, ps.Logger)
		if err != nil {
			return "", err
		}
		ps.SetTitleAndData("Added SVG ["+x.Key+"]", x)
		return controller.Render(r, as, &vsvg.View{Project: prj, SVG: x}, ps, "projects", prj.Key, svgBC(prj), x.Key)
	})
}

func SVGAdd(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.add", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		qa := r.URL.Query()
		src := strings.TrimSpace(qa.Get("src"))
		if src == "" {
			return controller.ERsp("must provide [src]")
		}
		tgt := util.OrDefault(qa.Get("tgt"), strings.TrimSuffix(src, "-solid"))
		prj, err := GetProject(r, as)
		if err != nil {
			return "", err
		}
		pfs, err := as.Services.Projects.GetFilesystem(prj)
		if err != nil {
			return "", err
		}
		x, err := svg.AddToProject(ps.Context, prj.Key, pfs, src, tgt)
		if err != nil {
			return "", err
		}
		_, err = svg.Build(pfs, prj, ps.Logger)
		if err != nil {
			return "", err
		}
		ps.SetTitleAndData("Added SVG ["+x.Key+"]", x)
		return controller.Render(r, as, &vsvg.View{Project: prj, SVG: x}, ps, "projects", prj.Key, svgBC(prj), x.Key)
	})
}

func SVGSetApp(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.set.app", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		prj, fs, key, err := prjAndIcon(r, as)
		if err != nil {
			return "", err
		}
		cfg := cutil.QueryStringAsMap(ps.URI)
		if page := HandleLoad(cfg, r.URL, "Generating icons"); page != nil {
			return controller.Render(r, as, page, ps, "projects", prj.Key, svgBC(prj), "App Icon")
		}
		if prj.AppIconSource() != "" {
			return "", errors.New("clear the custom app icon source before selecting a library icon")
		}
		updated := *prj
		updated.Icon = key
		if err = svg.RefreshAppIcon(ps.Context, &updated, fs, ps.Logger); err != nil {
			return "", errors.Wrap(err, "unable to set app icon to ["+key+"]")
		}
		if err = as.Services.Projects.Save(&updated, ps.Logger); err != nil {
			return "", errors.Wrap(err, "unable to save project icon ["+key+"]")
		}
		prj.Icon = updated.Icon
		return controller.FlashAndRedir(true, "set SVG ["+key+"] as app icon", svgPath+prj.Key, ps)
	})
}

func SVGRefreshApp(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.refresh.app", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		prj, err := GetProject(r, as)
		if err != nil {
			return "", err
		}
		cfg := cutil.QueryStringAsMap(ps.URI)
		if page := HandleLoad(cfg, r.URL, "Generating app icons"); page != nil {
			return controller.Render(r, as, page, ps, "projects", prj.Key, svgBC(prj), "Refresh App Icon")
		}
		pfs, err := as.Services.Projects.GetFilesystem(prj)
		if err != nil {
			return "", err
		}
		err = svg.RefreshAppIcons(ps.Context, prj, pfs, r.URL.Query().Get("target"), ps.Logger)
		if err != nil {
			return "", errors.Wrap(err, "unable to refresh app icon")
		}
		return controller.FlashAndRedir(true, "refreshed app icon", svgPath+prj.Key, ps)
	})
}

func SVGRemove(w http.ResponseWriter, r *http.Request) {
	controller.Act("svg.remove", w, r, func(as *app.State, ps *cutil.PageState) (string, error) {
		prj, fs, key, err := prjAndIcon(r, as)
		if err != nil {
			return "", err
		}
		if key == appString {
			return "", errors.New("you can't remove the app icon")
		}
		err = svg.Remove(prj.Key, fs, key, ps.Logger)
		if err != nil {
			return "", errors.Wrap(err, "unable to remove SVG ["+key+"]")
		}
		_, err = svg.Build(fs, prj, ps.Logger)
		if err != nil {
			return "", err
		}
		return controller.FlashAndRedir(true, "removed SVG ["+key+"]", svgPath+prj.Key, ps)
	})
}

func prjAndIcon(r *http.Request, as *app.State) (*project.Project, filesystem.FileLoader, string, error) {
	prj, err := GetProject(r, as)
	if err != nil {
		return nil, nil, "", err
	}
	pfs, err := as.Services.Projects.GetFilesystem(prj)
	if err != nil {
		return nil, nil, "", err
	}

	key, err := cutil.PathString(r, "icon", false)
	if err != nil {
		return nil, nil, "", err
	}
	return prj, pfs, key, nil
}
