# Run Nesto services on the local cluster

This page covers setting up the local k3d cluster that `joy` manages, and fixing the problems we hit along the way. It replaces the Kubernetes cluster that OrbStack used to provide.

Last verified: 2026-12-30, on an Apple silicon Mac with joy v0.113.0, k3d v5.9.0 and k3s v1.36.4.

## Before you start

You need:

- A Mac with more memory than the OrbStack VM. The VM takes 32 GiB, as described below.
- OrbStack, running. Check with `orbctl status`, and start it with `orbctl start` if it is stopped.
- Homebrew, plus the `gcloud` and 1Password (`op`) sign-ins. The setup reads secrets from 1Password.
- The StrongDM desktop app, installed and signed in.
- Access to the `nestoca` GitHub org, for the joy and catalog repositories.

## Set OrbStack's CPUs and memory

The whole OrbStack VM has to hold the cluster. At 16 GiB, several pods got OOMKilled. At 24 GiB the VM still ran out of memory. Raise it to 32 GiB and give it at least 8 CPUs, then restart it:

```sh
orbctl config set memory_mib 32768
orbctl config set cpu 8
orbctl stop
orbctl start
```

## Install the tools

Add the Nesto tap, then trust it. `brew trust` needs a recent Homebrew, so run `brew update` first.

```sh
brew tap nestoca/public
brew trust nestoca/public
```

Install the tools the setup calls:

```sh
brew install joy k3d helm yq kubeseal kubernetes-cli gh jq ossp-uuid
brew install --cask 1password-cli gcloud-cli
```

OrbStack provides `docker`.

The setup also runs `sdm logout`, which drops your other StrongDM connections. It also switches your current kube context. The StrongDM app ships its CLI inside the app bundle, so the setup needs it on your PATH. See [The `sdm` command is not found](#the-sdm-command-is-not-found).

Then clone the catalog into `~/.joy`:

```sh
joy setup
```

## Create the cluster

The cluster command lives under `alpha`. Use the `alpha` spelling exactly:

```sh
joy alpha cluster -e local setup --deploy
```

Add `--recreate` only when a `local` cluster already exists. It deletes that cluster and every workload in it before it builds a new one.

A failed setup leaves a half-built cluster behind. Run the setup again with `--recreate`, as described in [The setup says it failed to start the cluster](#the-setup-says-it-failed-to-start-the-cluster).

The setup creates a k3d cluster named `local`, which gives the context `k3d-local`. It then installs 21 dependencies (17 Helm charts and 4 manifests), along with `m2m-tokens` and `tenants`. This takes a long time.

With `--deploy` the setup also applies every release. When the apply ends, it prints `Initial apply finished` and keeps running to refresh the registry login and watch for file changes. Check the output above that line for `failed to process` errors. Then stop it with Ctrl-C once the pods are up. To apply the releases again, or after you change anything in the catalog at `~/.joy`, run:

```sh
joy alpha cluster -e local deploy
```

`deploy` applies the catalog as it is on disk, so it applies uncommitted edits. Other commands that read the catalog, such as `joy release list`, refuse to run while the catalog has uncommitted changes and say `uncommitted catalog changes detected`. Commit or discard your edit first.

Every pod should show `Running` or `Completed`. Completed pods are finished jobs. Jobs that show `Error` are explained in [Jobs show `Error` after a restart](#jobs-show-error-after-a-restart).

## Check the cluster

```sh
kubectl --context k3d-local get pods -A
```

Look for pods that are not `Running` or `Completed`.

After OrbStack or the cluster restarts, pods and Argo CD apps can show errors for several minutes. Wait for ordinary startup, then check again. A 401 from the registry does not clear by waiting alone. Refresh the pull secret instead, as described in [Pods show `ImagePullBackOff` with a 401 after a restart](#pods-show-imagepullbackoff-with-a-401-after-a-restart). On one restart, every service pod was ready about 6 minutes after the restart.

## Problems we hit, and the fixes

### The `sdm` command is not found

The setup stops at `sdm logout` with `sdm: command not found`. The `/usr/local/bin/sdm` link is missing.

The StrongDM app is in `/Applications` or in `~/Applications`. Point `SDM_APP` at the one that holds it:

```sh
SDM_APP=/Applications/SDM.app
[ -d "$SDM_APP" ] || SDM_APP=~/Applications/SDM.app
```

Then use one of these fixes. Run the StrongDM post-install step once, which links the CLI:

```sh
sudo "$SDM_APP/Contents/Resources/sdm.darwin" system desktop post-install
```

Or link the binary onto your PATH yourself:

```sh
mkdir -p ~/bin
ln -sf "$SDM_APP/Contents/Resources/sdm.darwin" ~/bin/sdm
```

Then add this line to `~/.zshrc` and open a new terminal:

```sh
export PATH="$HOME/bin:$PATH"
```

Check that `sdm --version` prints a version before you start the setup.

### The setup says it failed to start the cluster

Joy prints `failed to start local cluster` when a cluster named `local` already exists and you ran the setup without `--recreate`. Add the flag to delete it and start again:

```sh
joy alpha cluster -e local setup --recreate --deploy
```

This is destructive. It wipes every workload in the local cluster, so you start from nothing. To also reset the cached images, run `docker volume rm k3d-local-containerd` after the delete.

### The setup hangs before any chart installs

A missing `yq` makes the setup hang without any output. Install it with `brew install yq`, then run the setup again.

### The setup fails when it installs a source

A missing `helm` fails the setup with `helm: command not found`. Install it with `brew install helm`, then run the setup again.

### The setup stalls partway through

The setup waits quietly in two places. One is the volume steps, which wait for a volume to become `Available`. The other is watch mode, which starts once the initial apply ends. The command then prints `Initial apply finished` and keeps watching.

A Helm source that never becomes ready fails after 10 minutes, and a required project fails after about 3 minutes. List the pods that are not running:

```sh
kubectl --context k3d-local get pods -A --field-selector=status.phase!=Running,status.phase!=Succeeded
```

Fix the failing pod, then run `joy alpha cluster -e local deploy` to finish.

### Secrets in a release

Put secrets in a release as sealed ciphertext, not as a Kubernetes secret reference. With the `generic` chart, an env value written as `{secret: ...}` is treated as sealed data. A plain reference such as `{secret: some-secret/some-key}` is written into a SealedSecret, and the sealed-secrets controller rejects it:

```text
illegal base64 data at input byte 10
```

Seal the value with the local certificate:

```sh
op read 'op://<vault>/<item>/<field>' | joy sealed-secret seal -e local --no-prompt | pbcopy
```

Pipe the value in on stdin, so it never appears on the command line. Do not use `echo`, since that puts the value in your shell history.

Paste the ciphertext into the release's env block as `{secret: <ciphertext>}`.

Without `--no-prompt`, the command asks whether to trim trailing whitespace, and it opens a terminal to ask. The flag keeps the bytes unchanged.

### Jobs show `Error` after a restart

Jobs run on a schedule. A run that starts during boot can leave `Error` pods while MySQL is still starting. The authorization seeder and the tax-management onboard jobs can both do this. The next run completes, so wait for it before you act.

Old failed jobs stay in the cluster after a newer run completes. Check that the newest job is `Complete`, then delete the old failed job:

```sh
kubectl --context k3d-local get jobs -A
kubectl --context k3d-local delete job <old-failed-job-name> -n <namespace>
```

### Pods show `ImagePullBackOff` with a 401 after a restart

Pods that pull from `northamerica-northeast1-docker.pkg.dev/nesto-ci-78a3f2e6` fail with a 401 from the registry once the `gar-images` pull secret expires. The token in it lasts about an hour.

The refresh writes `gar-images` only to the namespaces listed under `registries.gar.namespaces` in `~/.joy/environments/local/cluster.yaml`, or to `default` when none are listed. If a failing pod runs in another namespace, add it to that list first. Its secret stays expired otherwise, and deleting the pod does not fix the pull.

Refresh the secret, then wait for the pods to pull again. If they still fail, delete them:

```sh
gcloud auth login
joy alpha cluster -e local auth
kubectl --context k3d-local delete pod <pod-name> -n <namespace>
```

Skip `gcloud auth login` if you are still signed in. Kubernetes waits up to 5 minutes between pulls, so give the pods a few minutes. To make a pod pull straight away, delete it.

To keep the secret fresh, leave `joy alpha cluster -e local auth --watch` running in a spare terminal. `deploy --watch` does the same.

Delete and recreate the cluster only if this does not work, as described in [The setup says it failed to start the cluster](#the-setup-says-it-failed-to-start-the-cluster).

### A pod logs `no migration found for version N`

The database holds a newer schema than the pinned image. The pod fails when it starts. Recreate the cluster, as described in [The setup says it failed to start the cluster](#the-setup-says-it-failed-to-start-the-cluster).

### Pods crash with `OOMKilled`

Six pods were in `CrashLoopBackOff` with `OOMKilled` as their last termination (exit code 137). Each one died seconds after it started. The cause is that the whole OrbStack VM runs out of memory. Raising the VM to 32 GiB fixed it. See [Set OrbStack's CPUs and memory](#set-orbstacks-cpus-and-memory).

To confirm the last termination reason for a pod, run:

```sh
kubectl --context k3d-local describe pod <pod-name> -n <namespace>
```

Get the namespace from the output of `kubectl --context k3d-local get pods -A`.
