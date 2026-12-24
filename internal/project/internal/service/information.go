package service

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/meltus-bwire/openet/internal/project/internal/domain"
)

// Information checks the project information file.
// @returns the state of the file and its required sections, and an error when the file
// leaves the project or cannot be read.
func (project *Project) Information() (domain.Information, error) {
	information := domain.Information{Path: fileProjectInformation, Sections: domain.ReadInformation("")}
	if project.Simulated {
		return information, nil
	}
	if _, err := os.Stat(filepath.Join(project.Root, fileProjectInformation)); os.IsNotExist(err) {
		return information, nil
	}
	path, size, err := project.contextPath(fileProjectInformation)
	if err != nil {
		return information, err
	}
	data, err := readStart(path)
	if err != nil {
		return information, err
	}
	information.Exists = true
	information.Cut = size > maximumContextFileBytes
	information.Sections = domain.ReadInformation(data)
	return information, nil
}

// CreateInformation writes an empty project information file with every required section
// to the project's main checkout.
// @returns an error when the project is a demo, the file already exists, its folder leaves
// the project or it cannot be written.
func (project *Project) CreateInformation() error {
	if project.Simulated {
		return errors.New("demo projects have no files")
	}
	path := filepath.Join(project.Root, fileProjectInformation)
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, sharedDirectoryMode); err != nil {
		return err
	}
	actual, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return err
	}
	if relative, problem := filepath.Rel(project.Root, actual); problem != nil || !filepath.IsLocal(relative) {
		return errors.New("the .openet folder leaves the project")
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, sharedFileMode)
	if os.IsExist(err) {
		return errors.New(fileProjectInformation + " already exists")
	}
	if err != nil {
		return err
	}
	_, err = io.WriteString(file, domain.InformationTemplate())
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	project.Event(0, "Created "+fileProjectInformation)
	return nil
}

// ProjectDocs reads the context files every agent of the project receives. The project
// information file comes first whenever it exists, also when other files are chosen.
// @returns the combined text, the files included, and an error when a file is not valid.
func (project *Project) ProjectDocs() (string, []domain.ContextFile, error) {
	chosen, files, err := project.ContextDocs(project.ContextFiles)
	if err != nil {
		return "", nil, err
	}
	information, err := project.Information()
	if err != nil {
		return "", nil, err
	}
	named := slices.ContainsFunc(files, func(file domain.ContextFile) bool {
		return strings.EqualFold(filepath.ToSlash(filepath.Clean(file.Name)), fileProjectInformation)
	})
	if information.Exists && !named {
		first, own, failure := project.ContextDocs([]string{fileProjectInformation})
		if failure != nil {
			return "", nil, failure
		}
		chosen, files = first+chosen, append(own, files...)
	}
	if problem := information.Problem(); problem != "" {
		chosen += "\n[" + problem + " Do not guess what is missing. Say that you do not know it.]\n"
	}
	return chosen, files, nil
}
