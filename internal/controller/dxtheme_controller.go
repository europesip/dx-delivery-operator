// SPDX-License-Identifier: MIT
// Copyright (c) 2026 EUROPESIP

package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	dxv1 "github.com/europesip/dx-delivery-operator/api/v1alpha1"
	"github.com/europesip/dx-delivery-operator/internal/dx"
	"github.com/europesip/dx-delivery-operator/internal/names"
	"github.com/europesip/dx-delivery-operator/internal/source"
)

// DXThemeReconciler keeps DX themes: a copy of a base theme with the files of a source, uploaded over WebDAV and
// registered with XMLAccess.
type DXThemeReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	*Shared
}

// +kubebuilder:rbac:groups=dx.europesip.com,resources=dxthemes,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=dx.europesip.com,resources=dxthemes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=dx.europesip.com,resources=dxthemes/finalizers,verbs=update

func themeFolder(t *dxv1.DXTheme) string {
	if t.Spec.Folder != "" {
		return t.Spec.Folder
	}
	return t.Name
}

func themeUniqueName(t *dxv1.DXTheme) string {
	if t.Spec.UniqueName != "" {
		return t.Spec.UniqueName
	}
	return fmt.Sprintf("dxop.%s.%s", t.Namespace, t.Name)
}

func themeBase(t *dxv1.DXTheme) (string, string) {
	f, u := t.Spec.Base.Folder, t.Spec.Base.UniqueName
	if f == "" {
		f = "Portal8.5"
	}
	if u == "" {
		u = "ibm.portal.85Theme"
	}
	return f, u
}

// Reconcile uploads and registers the theme when it changes, and restores it when it is deleted in DX.
func (r *DXThemeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	var t dxv1.DXTheme
	if err := r.Get(ctx, req.NamespacedName, &t); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !t.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(&t, Finalizer) {
			return ctrl.Result{}, nil
		}
		if t.Spec.DeletionPolicy == dxv1.DeletionDelete && t.Status.AppliedHash != "" {
			conn, err := r.Connection(ctx, r.Client, t.Namespace, t.Spec.ConnectionRef.Name)
			if err != nil {
				log.Info("cannot delete the theme in DX yet", "reason", err.Error())
				return ctrl.Result{RequeueAfter: waitShort}, nil
			}
			out, err := conn.Client.XMLAccess(ctx, dx.ThemeDeleteXML(themeUniqueName(&t)))
			if err == nil {
				if ok, msg := dx.XMLAccessOK(out); !ok && !containsNotFound(out) {
					err = fmt.Errorf("XMLAccess: %s", msg)
				}
			}
			if err == nil {
				err = conn.Client.DeleteThemeFolder(ctx, themeFolder(&t))
			}
			if err != nil {
				r.Recorder.Eventf(&t, nil, corev1.EventTypeWarning, "DeleteFailed", "Delete", "%v", err)
				return ctrl.Result{RequeueAfter: retryFailed}, nil
			}
			r.Recorder.Eventf(&t, nil, corev1.EventTypeNormal, "Deleted", "Delete", "theme %s deleted from DX", themeUniqueName(&t))
		}
		controllerutil.RemoveFinalizer(&t, Finalizer)
		return ctrl.Result{}, r.Update(ctx, &t)
	}
	if controllerutil.AddFinalizer(&t, Finalizer) {
		if err := r.Update(ctx, &t); err != nil {
			return ctrl.Result{}, err
		}
	}
	orig := t.DeepCopy()
	if t.Spec.Suspend {
		setCondition(&t.Status.Conditions, t.Generation, dxv1.ConditionReady, false, "Suspended", "reconciliation is suspended (spec.suspend)")
		return ctrl.Result{}, r.Status().Patch(ctx, &t, client.MergeFrom(orig))
	}
	res, err := r.reconcile(ctx, &t)
	t.Status.ObservedGeneration = t.Generation
	if uerr := r.Status().Patch(ctx, &t, client.MergeFrom(orig)); uerr != nil {
		return ctrl.Result{}, uerr
	}
	return res, err
}

func containsNotFound(xml string) bool { return strings.Contains(xml, "EJPXA0240E") }

func (r *DXThemeReconciler) reconcile(ctx context.Context, t *dxv1.DXTheme) (ctrl.Result, error) {
	gen := t.Generation
	fail := func(reason string, err error, after time.Duration) (ctrl.Result, error) {
		setCondition(&t.Status.Conditions, gen, dxv1.ConditionReady, false, reason, err.Error())
		if reason != "Waiting" {
			r.Recorder.Eventf(t, nil, corev1.EventTypeWarning, reason, "Reconcile", "%v", err)
		}
		return ctrl.Result{RequeueAfter: after}, nil
	}
	if err := Dependencies(ctx, r.Client, t.Namespace, t.Spec.DependsOn); err != nil {
		if isNotReady(err) {
			setCondition(&t.Status.Conditions, gen, dxv1.ConditionDependenciesReady, false, "Waiting", err.Error())
			return fail("Waiting", err, waitShort)
		}
		return ctrl.Result{}, err
	}
	setCondition(&t.Status.Conditions, gen, dxv1.ConditionDependenciesReady, true, "Ready", "all dependencies are ready")
	conn, err := r.Connection(ctx, r.Client, t.Namespace, t.Spec.ConnectionRef.Name)
	if err != nil {
		if isNotReady(err) {
			return fail("Waiting", err, waitShort)
		}
		return ctrl.Result{}, err
	}
	folder, un := themeFolder(t), themeUniqueName(t)
	baseFolder, baseUN := themeBase(t)
	rev := ""
	var srcDir string
	if t.Spec.Source != nil {
		tree, err := r.Fetcher.Fetch(ctx, t.Namespace, *t.Spec.Source)
		if err != nil {
			return fail("SourceError", err, retryFailed)
		}
		rev, srcDir = tree.Revision, tree.Dir
	}
	copyBase := t.Spec.Base.CopyFiles == nil || *t.Spec.Base.CopyFiles
	if !copyBase && srcDir == "" {
		return fail("InvalidSpec", fmt.Errorf("base.copyFiles: false needs a source with the files of the theme"), 0)
	}
	spec, _ := json.Marshal(struct {
		F, U, BF, BU, H, D, P, L string
		C                        bool
		T                        map[string]string
		R                        string
	}{folder, un, baseFolder, baseUN, t.Spec.HeadHTML, t.Spec.Description, t.Spec.Profile, t.Spec.Layout, copyBase, t.Spec.Titles, t.Spec.Registration})
	hash := hashOf(string(spec), rev, forceToken(t))

	// What is in DX: the registration (and its dxop.hash) and the WebDAV folder
	out, err := conn.Client.XMLAccess(ctx, dx.ThemeExportXML(un))
	if err != nil {
		return fail("DXError", err, retryFailed)
	}
	exp, err := dx.ParseThemeExport(out, un)
	if err != nil {
		return fail("DXError", err, retryFailed)
	}
	hasFolder, err := conn.Client.ThemeFolderExists(ctx, folder)
	if err != nil {
		return fail("DXError", err, retryFailed)
	}
	// The hash kept in DX is what counts: a reconcile that still sees the old object (empty status) after the theme was
	// just registered must not upload it again.
	filesOnly := t.Spec.Registration == "FilesOnly"
	inSync := exp.Exists && hasFolder && exp.Hash == hash
	if filesOnly { // no dxop.hash in DX: the registration is not ours; the files are checked by the folder and the status
		inSync = hasFolder && t.Status.AppliedHash == hash
	}
	reason, drift := "Created", ""
	switch {
	case inSync:
		setCondition(&t.Status.Conditions, gen, dxv1.ConditionDrifted, false, "InSync", "DX matches the resource")
		setCondition(&t.Status.Conditions, gen, dxv1.ConditionReady, true, "InSync", fmt.Sprintf("theme %s is in DX (dav:fs-type1/themes/%s/)", un, folder))
		t.Status.UniqueName, t.Status.AppliedHash = un, hash
		return ctrl.Result{RequeueAfter: conn.Resync()}, nil
	case filesOnly && t.Status.AppliedHash != "" && !hasFolder:
		drift, reason = "the WebDAV folder of the theme was deleted in DX", "Restored"
	case filesOnly && t.Status.AppliedHash != "":
		reason = "Updated"
	case t.Status.AppliedHash != "" && (!exp.Exists || !hasFolder):
		drift = "the theme was deleted in DX"
		if exp.Exists {
			drift = "the WebDAV folder of the theme was deleted in DX"
		}
		reason = "Restored"
	case t.Status.AppliedHash != "":
		reason = "Updated"
	}
	if drift != "" && t.Spec.DriftPolicy == dxv1.DriftReport {
		setCondition(&t.Status.Conditions, gen, dxv1.ConditionDrifted, true, "Drifted", drift)
		setCondition(&t.Status.Conditions, gen, dxv1.ConditionReady, false, "Drifted", drift)
		r.Recorder.Eventf(t, nil, corev1.EventTypeWarning, "Drifted", "Check", "%s (driftPolicy Report: not restored)", drift)
		return ctrl.Result{RequeueAfter: conn.Resync()}, nil
	}
	if drift != "" {
		r.Recorder.Eventf(t, nil, corev1.EventTypeWarning, "Drifted", "Check", "%s: restoring it", drift)
	}

	// 1. The files: the base theme, then the source on top, then the head HTML
	work := filepath.Join(r.WorkDir, "themes", t.Namespace+"-"+t.Name)
	_ = os.RemoveAll(work)
	if err := os.MkdirAll(work, 0o755); err != nil {
		return ctrl.Result{}, err
	}
	defer os.RemoveAll(work) //nolint:errcheck
	if copyBase {
		if _, err := conn.Client.DownloadTheme(ctx, baseFolder, work); err != nil {
			return fail("BaseThemeError", fmt.Errorf("copy of the base theme %s: %w", baseFolder, err), retryFailed)
		}
	}
	if srcDir != "" {
		// a bundle of DXExport (parts.themes) carries the WebDAV folder as themes/theme-<name>-webdav.zip: unpack it
		if z := webdavZip(srcDir, un); z != "" {
			if _, err := source.ExtractArchive(z, work); err != nil {
				return fail("SourceError", fmt.Errorf("unpack %s: %w", filepath.Base(z), err), retryFailed)
			}
		} else if err := copyTree(srcDir, work); err != nil {
			return ctrl.Result{}, err
		}
	}
	if t.Spec.HeadHTML != "" {
		n, err := dx.AddToHead(work, t.Spec.HeadHTML)
		if err != nil {
			return ctrl.Result{}, err
		}
		if n == 0 {
			return fail("BaseThemeError", fmt.Errorf("no theme*.html with </head> in the base theme %s", baseFolder), retryFailed)
		}
	}
	// 2. Upload, then register (copy of the base registration)
	files, err := conn.Client.UploadTheme(ctx, folder, work)
	var rej *dx.RejectedFilesError
	if errors.As(err, &rej) && filesOnly {
		// a theme of another DX: the files this DX does not accept are reported, the theme goes on
		r.Recorder.Eventf(t, nil, corev1.EventTypeWarning, "FilesRejected", "Apply", "theme %s: %v", un, err)
		err = nil
	}
	if err != nil {
		return fail("UploadFailed", err, retryFailed)
	}
	if filesOnly {
		t.Status.UniqueName, t.Status.AppliedHash, t.Status.SourceRevision, t.Status.Files, t.Status.LastApplyTime = un, hash, rev, files, now()
		r.Recorder.Eventf(t, nil, corev1.EventTypeNormal, reason, "Apply", "theme %s: %d files in dav:fs-type1/themes/%s/ (registration: FilesOnly)", un, files, folder)
		msg := fmt.Sprintf("files of theme %s are in DX (dav:fs-type1/themes/%s/); registration FilesOnly", un, folder)
		if !exp.Exists {
			msg += ": the theme is not registered yet (run the DXXMLAccess of its registration)"
		}
		setCondition(&t.Status.Conditions, gen, dxv1.ConditionDrifted, false, "InSync", "DX matches the resource")
		setCondition(&t.Status.Conditions, gen, dxv1.ConditionReady, true, reason, msg)
		return ctrl.Result{RequeueAfter: conn.Resync()}, nil
	}
	baseOut, err := conn.Client.XMLAccess(ctx, dx.ThemeExportXML(baseUN))
	if err != nil {
		return fail("DXError", err, retryFailed)
	}
	if ok, msg := dx.XMLAccessOK(baseOut); !ok {
		return fail("BaseThemeError", fmt.Errorf("export of the base theme %s: %s", baseUN, msg), retryFailed)
	}
	reg, err := dx.ThemeRegisterXML(baseOut, dx.ThemeRegistration{UniqueName: un, Folder: folder, BaseUniqueName: baseUN, BaseFolder: baseFolder,
		Titles: t.Spec.Titles, Description: t.Spec.Description, Hash: hash, Profile: t.Spec.Profile, Layout: t.Spec.Layout})
	if err != nil {
		return fail("BaseThemeError", err, retryFailed)
	}
	res, err := conn.Client.XMLAccess(ctx, reg)
	if err != nil {
		return fail("DXError", err, retryFailed)
	}
	if ok, msg := dx.XMLAccessOK(res); !ok {
		return fail("RegisterFailed", fmt.Errorf("XMLAccess registration of %s: %s", un, msg), retryFailed)
	}
	t.Status.UniqueName, t.Status.AppliedHash, t.Status.SourceRevision, t.Status.Files, t.Status.LastApplyTime = un, hash, rev, files, now()
	r.Recorder.Eventf(t, nil, corev1.EventTypeNormal, reason, "Apply", "theme %s: %d files in dav:fs-type1/themes/%s/, registered", un, files, folder)
	setCondition(&t.Status.Conditions, gen, dxv1.ConditionDrifted, false, "InSync", "DX matches the resource")
	setCondition(&t.Status.Conditions, gen, dxv1.ConditionReady, true, reason, fmt.Sprintf("theme %s is in DX (dav:fs-type1/themes/%s/)", un, folder))
	return ctrl.Result{RequeueAfter: conn.Resync()}, nil
}

// copyTree copies the files of src over dst.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func themeRefs(list *dxv1.DXThemeList) map[client.ObjectKey][]refersTo {
	out := map[client.ObjectKey][]refersTo{}
	for i := range list.Items {
		t := &list.Items[i]
		rs := []refersTo{{"DXConnection", t.Spec.ConnectionRef.Name}}
		if t.Spec.Source != nil && t.Spec.Source.ConfigMap != nil {
			rs = append(rs, refersTo{"ConfigMap", t.Spec.Source.ConfigMap.Name})
		}
		for _, d := range t.Spec.DependsOn {
			rs = append(rs, refersTo{d.Kind, d.Name})
		}
		out[client.ObjectKeyFromObject(t)] = rs
	}
	return out
}

// SetupWithManager sets up the controller.
func (r *DXThemeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	newList := func() *dxv1.DXThemeList { return &dxv1.DXThemeList{} }
	m := func(kind string) handler.EventHandler {
		return handler.EnqueueRequestsFromMapFunc(mapReferrers(r.Client, newList, themeRefs, kind))
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&dxv1.DXTheme{}, builder.WithPredicates(predicate.Or(predicate.GenerationChangedPredicate{}, predicate.AnnotationChangedPredicate{}))).
		Watches(&corev1.ConfigMap{}, m("ConfigMap")).
		Watches(&dxv1.DXConnection{}, m("DXConnection")).
		Named("dxtheme").
		Complete(r)
}

// themeSlug names the theme files of a bundle (themes/theme-<slug>.xml, themes/theme-<slug>-webdav.zip): the unique
// name without custom.portal.theme., transliterated like every name from a DX title (issue #87):
// "custom.portal.theme.Intranet ÓRBITA" -> intranet-orbita. DX Transfer Studio writes the same names (themeSlug in its
// internal/engine/bundle.go, on the twin of internal/names).
func themeSlug(uniqueName string) string {
	return names.Slug(strings.TrimPrefix(strings.TrimSpace(uniqueName), "custom.portal.theme."))
}

// themeZipNames: the names under which the WebDAV zip of a theme can be in a bundle, newest rule first. Bundles made
// before issue #87 used the old rule (lower case, [^a-z0-9-]+ -> "-", no transliteration): "intranet-rbita" for
// "Intranet ÓRBITA"; the operator did not trim the dashes at the ends, DX Transfer Studio did. Artifacts already in a
// registry keep working.
func themeZipNames(uniqueName string) []string {
	oldOperator := unsafeChars.ReplaceAllString(strings.ToLower(strings.TrimPrefix(strings.TrimSpace(uniqueName), "custom.portal.theme.")), "-")
	var out []string
	seen := map[string]bool{}
	for _, s := range []string{themeSlug(uniqueName), oldOperator, strings.Trim(oldOperator, "-")} {
		if f := "theme-" + s + "-webdav.zip"; !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

// webdavZip finds the WebDAV folder of a theme in a DXExport bundle: themes/theme-<name>-webdav.zip. With several
// themes in the bundle, the one of this unique name (custom.portal.theme.<name>), under the current name or the name of
// the old rule (themeZipNames); "" when the source is not a bundle.
func webdavZip(dir, uniqueName string) string {
	var found []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), "-webdav.zip") {
			found = append(found, p)
		}
		return nil
	})
	if len(found) == 1 {
		return found[0]
	}
	for _, want := range themeZipNames(uniqueName) {
		for _, f := range found {
			if filepath.Base(f) == want {
				return f
			}
		}
	}
	return ""
}
