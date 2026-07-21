package tui

import (
	"bufio"
	"fmt"
	"io"

	"rushw/src/internal/app"
	"rushw/src/internal/domain"
	"rushw/src/internal/export"
	"rushw/src/internal/render"
)

const defaultExportFile = "rushw_export.txt"

var menuActions = []string{
	"Add entry", "Find entries", "Edit entry", "Delete entry",
	"Preview entry", "Preview cards", "Export", "Quit",
}

// RunMenu runs the top-level interactive menu loop.
func RunMenu(svc *app.Service, in io.Reader, out io.Writer) error {
	r := bufio.NewReader(in)
	for {
		choice, err := RunSelect("rushw - Russian study entries", menuActions)
		if err != nil {
			return err
		}
		if choice < 0 || menuActions[choice] == "Quit" {
			return nil
		}
		if err := dispatch(menuActions[choice], svc, r, out); err != nil {
			fmt.Fprintf(out, "Error: %v\n", err)
		}
	}
}

func dispatch(action string, svc *app.Service, r *bufio.Reader, out io.Writer) error {
	switch action {
	case "Add entry":
		return menuAdd(svc, out)
	case "Find entries":
		return menuFind(svc, r, out)
	case "Edit entry":
		return menuEdit(svc, r, out)
	case "Delete entry":
		return menuDelete(svc, r, out)
	case "Preview entry":
		return menuPreviewEntry(svc, r, out)
	case "Preview cards":
		return menuPreviewCards(svc, r, out)
	case "Export":
		return menuExport(svc, r, out)
	}
	return nil
}

func menuAdd(svc *app.Service, out io.Writer) error {
	specs := domain.AllSpecs()
	labels := make([]string, len(specs))
	for i, s := range specs {
		labels[i] = domain.Humanize(s.UserName)
	}
	choice, err := RunSelect("Choose an entry type", labels)
	if err != nil || choice < 0 {
		return err
	}
	spec := specs[choice]
	e, saved, err := RunForm(spec, ModeAdd, nil)
	if err != nil || !saved {
		return err
	}
	if err := svc.Create(e); err != nil {
		return err
	}
	fmt.Fprintf(out, "Created %s entry %s\n", spec.UserName, e.ID)
	return nil
}

func menuFind(svc *app.Service, r *bufio.Reader, out io.Writer) error {
	query, err := prompt(r, out, "Search: ")
	if err != nil {
		return err
	}
	ids, err := svc.Find(query)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		fmt.Fprintln(out, "No matches.")
		return nil
	}
	for _, id := range ids {
		e, err := svc.Get(id)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s  (%s) %s\n", id, e.Type, e.Title())
	}
	return nil
}

func menuEdit(svc *app.Service, r *bufio.Reader, out io.Writer) error {
	id, err := prompt(r, out, "Entry ID: ")
	if err != nil {
		return err
	}
	e, err := svc.Get(id)
	if err != nil {
		return err
	}
	edited, saved, err := RunForm(e.Spec(), ModeEdit, e)
	if err != nil || !saved {
		return err
	}
	if err := svc.Update(edited); err != nil {
		return err
	}
	fmt.Fprintf(out, "Updated entry %s\n", id)
	return nil
}

func menuDelete(svc *app.Service, r *bufio.Reader, out io.Writer) error {
	id, err := prompt(r, out, "Entry ID: ")
	if err != nil {
		return err
	}
	e, err := svc.Get(id)
	if err != nil {
		return err
	}
	cs, err := svc.Cards(id)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, render.Entry(e))
	fmt.Fprintln(out, "Cards that will be removed:")
	fmt.Fprint(out, render.Cards(cs))
	if !confirm(r, out, "\nPermanently delete this entry?") {
		fmt.Fprintln(out, "Canceled.")
		return nil
	}
	if err := svc.Delete(id); err != nil {
		return err
	}
	fmt.Fprintf(out, "Deleted entry %s\n", id)
	return nil
}

func menuPreviewEntry(svc *app.Service, r *bufio.Reader, out io.Writer) error {
	id, err := prompt(r, out, "Entry ID: ")
	if err != nil {
		return err
	}
	e, err := svc.Get(id)
	if err != nil {
		return err
	}
	fmt.Fprint(out, render.Entry(e))
	return nil
}

func menuPreviewCards(svc *app.Service, r *bufio.Reader, out io.Writer) error {
	id, err := prompt(r, out, "Entry ID: ")
	if err != nil {
		return err
	}
	cs, err := svc.Cards(id)
	if err != nil {
		return err
	}
	fmt.Fprint(out, render.Cards(cs))
	return nil
}

func menuExport(svc *app.Service, r *bufio.Reader, out io.Writer) error {
	path, err := prompt(r, out, fmt.Sprintf("Output file [%s]: ", defaultExportFile))
	if err != nil {
		return err
	}
	if path == "" {
		path = defaultExportFile
	}
	n, err := svc.Export(nil, export.Options{OutputPath: path})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Exported %d cards to %s\n", n, path)
	return nil
}
