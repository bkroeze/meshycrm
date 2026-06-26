package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/toon"
)

var contactAllowedFields = map[string]bool{
	"id": true, "name": true, "kind": true, "summary": true, "access": true,
}

func commandContacts(ctx context.Context, cc commandContext, args []string) int {
	if len(args) == 0 || args[0] == "--help" {
		writeContactHelp(cc.runtime.Stdout)
		return 0
	}
	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("contacts list", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		fieldsRaw := fs.String("fields", "", "comma-separated fields")
		queryRaw := fs.String("query", "", "search query")
		if err := fs.Parse(args[1:]); err != nil {
			return writeUsage(cc, "invalid contacts list flags", "Run `meshycrm contacts list --fields id,name,kind`")
		}
		fields, err := parseFields(*fieldsRaw, []string{"id", "name", "kind"}, contactAllowedFields)
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm contacts list --fields id,name,kind,summary,access`")
		}
		results, err := listContacts(ctx, cc, *queryRaw)
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm contacts list` after resolving the store error")
		}
		out := toon.New()
		if len(results) == 0 {
			out.Scalar("contacts", "0 contacts found")
		} else {
			rows := make([][]string, 0, len(results))
			for _, contact := range results {
				rows = append(rows, contactRow(contact, fields))
			}
			out.Table("contacts", fields, rows)
		}
		out.Help([]string{cc.Command("contacts view <id>") + " to see details", cc.Command("contacts list --fields id,name,kind,summary") + " for more context"})
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	case "view":
		if len(args) < 2 {
			return writeUsage(cc, "contact id is required", "Run `meshycrm contacts view <id>`")
		}
		full := hasFlag(args[2:], "--full")
		result, err := cc.query.GetContact(ctx, core.ID(args[1]), cc.config.Policy)
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm contacts list` to find contact ids")
		}
		contact := result.Contact
		out := toon.New()
		out.Object("contact", func(o *toon.Builder) {
			o.Scalar("id", contact.ID)
			o.Scalar("name", contact.Name)
			o.Scalar("kind", contact.Kind)
			o.Scalar("access", contact.Access)
		})
		if len(result.Notes) == 0 {
			out.Scalar("notes", "0 permitted notes found")
		} else {
			rows := make([][]string, 0, len(result.Notes))
			truncated := false
			for _, note := range result.Notes {
				body, wasTruncated := truncate(note.Body, 500, full)
				truncated = truncated || wasTruncated
				rows = append(rows, []string{string(note.ID), note.Title, fmt.Sprint(note.Private), body})
			}
			out.Table("notes", []string{"id", "title", "private", "body"}, rows)
			if truncated {
				out.Help([]string{cc.Command(fmt.Sprintf("contacts view %s --full", contact.ID)) + " to see complete note bodies"})
			}
		}
		if len(result.Relationships) > 0 {
			rows := make([][]string, 0, len(result.Relationships))
			for _, rel := range result.Relationships {
				rows = append(rows, []string{string(rel.ID), string(rel.Kind), string(rel.FromContactID), string(rel.ToContactID)})
			}
			out.Table("relationships", []string{"id", "kind", "from", "to"}, rows)
		}
		var dateRows [][]string
		for _, date := range result.Dates {
			dateRows = append(dateRows, []string{string(date.ID), string(date.Kind), core.DateOnly(date.Date), fmt.Sprint(date.RecursAnnually)})
		}
		if len(dateRows) > 0 {
			out.Table("dates", []string{"id", "kind", "date", "recurs"}, dateRows)
		}
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	default:
		return writeUsage(cc, "unknown contacts command "+args[0], "Run `meshycrm contacts --help`")
	}
}

func listContacts(ctx context.Context, cc commandContext, term string) ([]core.Contact, error) {
	if term == "" {
		return cc.query.ListContacts(ctx, "", cc.config.Policy)
	}
	results, err := cc.query.SearchContacts(ctx, term, cc.config.Policy)
	if err != nil {
		return nil, err
	}
	contacts := make([]core.Contact, 0, len(results))
	for _, result := range results {
		contacts = append(contacts, result.Contact)
	}
	return contacts, nil
}

func contactRow(contact core.Contact, fields []string) []string {
	row := make([]string, 0, len(fields))
	for _, field := range fields {
		switch field {
		case "id":
			row = append(row, string(contact.ID))
		case "name":
			row = append(row, contact.Name)
		case "kind":
			row = append(row, string(contact.Kind))
		case "summary":
			row = append(row, contact.Summary)
		case "access":
			row = append(row, string(contact.Access))
		}
	}
	return row
}

func writeContactHelp(stdout io.Writer) {
	out := toon.New()
	out.Scalar("command", "meshycrm contacts")
	out.List("subcommands", []string{"list [--query <text>] [--fields id,name,kind]", "view <id> [--full]"})
	out.Help([]string{"Run `meshycrm contacts list`"})
	fmt.Fprint(stdout, out.String())
}
