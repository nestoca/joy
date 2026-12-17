# Run Nesto services on the local cluster

This page covers setting up the local k3d cluster that `joy` manages, and fixing the problems we hit along the way. It replaces the Kubernetes cluster that OrbStack used to provide.

Last verified: 2026-12-15, on an Apple silicon Mac with joy v0.112.0, k3d v5.9.0 and k3s v1.36.4.

## Before you start

You need:

- A Mac with 32 GB of memory or more. The cluster needs 24 GiB of it for OrbStack, as described below.
- OrbStack, running. Check with `orbctl status`, and start it with `orbctl start` if it is stopped.
- Homebrew, plus the `gcloud` and 1Password (`op`) sign-ins. The setup reads secrets from 1Password.
- The StrongDM desktop app, installed and signed in.
- Access to the `nestoca` GitHub org, for the joy and catalog repositories.

## Set OrbStack's memory

The whole OrbStack VM has to hold the cluster. At 16 GiB, several pods got OOMKilled. Raise the VM to 24 GiB, then restart it:

```sh
orbctl config set memory_mib 24576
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
joy alpha cluster -e local setup --recreate --deploy
```

The setup creates a k3d cluster named `local`, which gives the context `k3d-local`. It then installs about 21 dependency charts, along with `m2m-tokens` and `tenants`. The run takes a long time. Give it about 8 CPUs and 16 GiB of memory.

The setup does not deploy every service. To deploy the rest, run:

```sh
joy alpha cluster -e local deploy
```

The full deploy gave 129 pods: 126 Running, 1 Completed and 2 in Error. The 2 Error pods belong to a seeder cron run that started during boot, and the next run completes. Run the deploy again after you change anything in the catalog at `~/.joy`.

## Check the cluster

```sh
kubectl --context k3d-local get pods -A
```

Look for pods that are not `Running` or `Completed`.

## Problems we hit, and the fixes

### The `sdm` command is not found

The setup stops at `sdm logout` with `sdm: command not found`. The `/usr/local/bin/sdm` link is missing. Use one of these fixes:

Run the StrongDM post-install step once, which links the CLI:

```sh
sudo /Applications/SDM.app/Contents/Resources/sdm.darwin system desktop post-install
```

Or link the binary onto your PATH yourself:

```sh
mkdir -p ~/bin
ln -sf /Applications/SDM.app/Contents/Resources/sdm.darwin ~/bin/sdm
```

Then put `~/bin` on your PATH before you run the setup.

A failed setup leaves a half-built cluster behind. Delete it before you run the setup again, as described in [The setup refuses because the cluster exists](#the-setup-refuses-because-the-cluster-exists).

### The setup refuses because the cluster exists

`joy alpha cluster -e local setup` refuses to run when a cluster named `local` already exists. Delete the cluster, then run the setup again:

```sh
joy alpha cluster delete -e local
joy alpha cluster -e local setup --recreate --deploy
```

This is destructive. The delete wipes every workload in the local cluster, so you start from nothing.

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

### The authorization seeder shows `Error`

The seeder runs as a job on a schedule. A seeder cron job that starts during boot can show `Error` pods. The next run completes, so wait for it before you act.

Old failed jobs stay in the cluster after a newer run completes. Check that the newest job is `Complete`, then delete the old failed job:

```sh
kubectl --context k3d-local get jobs -A | grep seeder
kubectl --context k3d-local delete job <old-failed-job-name> -n default
```

### Pods show `ImagePullBackOff` with a 401 after a restart

After a restart, pods that pull from `northamerica-northeast1-docker.pkg.dev/nesto-ci-78a3f2e6` fail with a 401 from the registry. Running `gcloud auth login` and then `joy alpha cluster auth -e local` does not fix it, because that does not refresh the `gar-images` pull secrets in the `default` and `platform` namespaces.

What fixed it: delete the cluster, set it up again, then deploy. The setup rebuilds the `gar-images` pull secrets, and after the deploy no pod failed to pull.

```sh
joy alpha cluster delete -e local
joy alpha cluster -e local setup --recreate --deploy
joy alpha cluster -e local deploy
```

The delete wipes every workload in the local cluster, as described in [The setup refuses because the cluster exists](#the-setup-refuses-because-the-cluster-exists).

### Pods crash with `OOMKilled`

Six pods were in `CrashLoopBackOff` with `OOMKilled` as their last termination (exit code 137). Each one died seconds after it started. The cause is that the whole OrbStack VM runs out of memory. Raising the VM to 24 GiB fixed it. See [Set OrbStack's memory](#set-orbstacks-memory).

To confirm the last termination reason for a pod, run:

```sh
kubectl --context k3d-local describe pod <pod-name>
```

For a pod outside the `default` namespace, add `-n <namespace>`, for example `-n argocd` for the argocd application controller.