# Run Nesto services on the local cluster

This page covers setting up the local k3d cluster that `joy` manages, and fixing the problems we hit while setting it up. It replaces the older OrbStack-based setup.

Last verified: 2026-12-15, on an Apple silicon Mac with joy v0.112.0, k3d v5.9.0 and k3s v1.36.4.

## Before you start

You need:

- OrbStack, running. Check with `orbctl status`, and start it with `orbctl start` if it is stopped.
- Homebrew, plus the `gcloud` and 1Password (`op`) sign-ins. The setup reads secrets from 1Password.
- Access to the `nestoca` GitHub org, for the joy and catalog repositories.

## Install the tools

Trust the Nesto tap once, then install the tools the setup calls:

```sh
brew trust nestoca/public
brew install joy k3d helm yq kubeseal
```

The setup also runs `sdm logout`, and the StrongDM app ships its CLI inside the app bundle. Link it so it is on your PATH:

```sh
mkdir -p ~/bin
ln -sf /Applications/sdm.app/Contents/Resources/sdm.darwin ~/bin/sdm
```

Put `~/bin` on your PATH before you run the setup.

## Create the cluster

The cluster command lives under `alpha`. Use the `alpha` spelling exactly:

```sh
joy alpha cluster -e local setup --recreate --deploy
```

The setup creates a k3d cluster named `local`, which gives the context `k3d-local`. It then installs about 21 dependency charts and applies the releases from the local catalog at `~/.joy`. The run takes a long time. Give it about 8 CPUs and 16 GiB of memory.

After the first install, apply catalog changes with:

```sh
joy alpha cluster -e local deploy
```

## Check the cluster

```sh
kubectl --context k3d-local get pods -A
```

Look for pods that are not `Running` or `Completed`. The last full check after setup showed most pods Running, with a handful crashing.

## Problems we hit, and the fixes

### The `sdm` command is not found

The setup stops at `sdm logout`. Link the binary as shown above and run the setup again.

### `helm` or `yq` is missing

The setup fails on the first chart install with `helm: command not found`. Install both with Homebrew, then run the setup again.

### The setup stalls partway through the releases

A release that never becomes ready stops the run without an error. List the pods that are not Running. Fix the failing pod, then run `joy alpha cluster -e local deploy` to finish.

### Secrets in a release

Put secrets in a release as sealed ciphertext, not as a Kubernetes secret reference. The `generic` chart treats an env value written as `{secret: ...}` as sealed data. A plain reference such as `{secret: some-secret/some-key}` is written into a SealedSecret, and the sealed-secrets controller rejects it:

```text
illegal base64 data at input byte 10
```

Seal the value with the local certificate:

```sh
joy sealed-secret seal -e local
```

Pipe the value in on stdin, so it never appears on the command line. Paste the ciphertext into the release's env block as `{secret: <ciphertext>}`.

For a key file that ends with a newline, add `--no-prompt`. Without it, the command asks whether to trim trailing space, and that prompt needs a terminal. The flag keeps the bytes unchanged.

Sealed values are local state until they are committed to the catalog. A catalog update or a fresh setup can overwrite the local edit, so re-seal the value after either.

### The authorization seeder job shows `Error`

The seeder runs as a job. Old failed jobs stay in the cluster after a newer run completes. Check that the newest job is `Complete`, then delete the old failed job:

```sh
kubectl --context k3d-local get jobs -A | grep seeder
kubectl --context k3d-local delete job <old-failed-job-name> -n default
```

### A CronJob pod shows `ErrImagePull`

A scheduled job pod can fail to pull its image. We have not confirmed the cause. One candidate is the Google Artifact Registry sign-in, which needs a fresh token. Check that `gcloud` is signed in, then re-run the deploy and see whether the next scheduled run pulls the image.

### Pods crash with `OOMKilled`

Six pods were in `CrashLoopBackOff` when this page was last verified. Each one's last termination was `OOMKilled` (exit code 137), and each died seconds after it started:

- `argo-cd-argocd-application-controller-0` (namespace `argocd`)
- `authz-sync-debezium-debezium-server`
- `clamav-api`
- `eventoutbox-debezium-debezium-server`
- `kafka-connect-dev`
- `maestro-graphs-api`

The releases we checked set no memory limit, and the node reported no memory pressure. The cause is not confirmed. The likely candidate is the memory available to the Docker VM under OrbStack, which we have not measured. Confirm the last termination reason with:

```sh
kubectl --context k3d-local describe pod <pod-name>
```

Do not treat this as fixed. The pods keep restarting until the memory question is answered.
