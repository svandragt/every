import json
import os
import re
import subprocess


DEPENDABOT = "dependabot[bot]"
MANIFESTS = {"go.mod", "go.sum", "package.json", "package-lock.json"}
SAFE_TYPES = {"version-update:semver-patch", "version-update:semver-minor"}


def safe_update(message):
    # Use the metadata at the end of the signed commit, after any release notes.
    _, marker, trailer = message.rpartition("\n---\nupdated-dependencies:\n")
    metadata = re.fullmatch(
        r"(?P<entries>.*?)^\.\.\.\n"
        r"(?:\nSigned-off-by: dependabot\[bot\] <support@github\.com>\n?)?\Z",
        trailer,
        re.MULTILINE | re.DOTALL,
    )
    if not marker or not metadata:
        return False

    entries = re.split(r"(?m)^- ", metadata["entries"])
    if entries[0] or len(entries) < 2:
        return False

    for entry in entries[1:]:
        kinds = re.findall(r"(?m)^  update-type: (.*)$", entry)
        if not entry.startswith("dependency-name: ") or len(kinds) != 1 or kinds[0] not in SAFE_TYPES:
            return False
    return True


def eligible(repository, run, pr, jobs, rules, files, commits):
    passing_test = [job["conclusion"] for job in jobs if job["name"] == "test"]
    if (
        run["path"] != ".github/workflows/test.yml"
        or run["event"] != "pull_request"
        or run["conclusion"] != "success"
        or passing_test != ["success"]
    ):
        return False

    if (
        pr["user"]["login"] != DEPENDABOT
        or pr["state"] != "open"
        or pr["draft"]
        or pr["base"]["ref"] != "main"
        or pr["base"]["repo"]["full_name"] != repository
        or (pr["head"]["repo"] or {}).get("full_name") != repository
        or pr["head"]["sha"] != run["head_sha"]
    ):
        return False

    # The rule must require the branch to be current and bind test to GitHub Actions.
    required_test = any(
        rule["parameters"]["strict_required_status_checks_policy"]
        and {"context": "test", "integration_id": 15368}
        in rule["parameters"]["required_status_checks"]
        for rule in rules
        if rule["type"] == "required_status_checks"
    )
    if not required_test or not files or len(files) != pr["changed_files"]:
        return False
    if any(
        file["filename"] not in MANIFESTS or file["status"] != "modified"
        for file in files
    ):
        return False

    return (
        bool(commits)
        and len(commits) == pr["commits"]
        and commits[-1]["sha"] == run["head_sha"]
        and all(
            (commit["author"] or {}).get("login") == DEPENDABOT
            and commit["commit"]["verification"]["verified"] is True
            and safe_update(commit["commit"]["message"])
            for commit in commits
        )
    )


def github_api(endpoint, *args):
    result = subprocess.check_output(["gh", "api", endpoint, *args], text=True)
    return json.loads(result)


def main():
    with open(os.environ["GITHUB_EVENT_PATH"], encoding="utf-8") as payload:
        run = json.load(payload)["workflow_run"]
    if len(run["pull_requests"]) != 1:
        print("The test run must identify one pull request.")
        return

    repository = os.environ["GITHUB_REPOSITORY"]
    repo_api = f"repos/{repository}"
    number = run["pull_requests"][0]["number"]
    pr_api = f"{repo_api}/pulls/{number}"
    pr = github_api(pr_api)
    rules = github_api(f"{repo_api}/rules/branches/main")
    jobs = github_api(
        f"{repo_api}/actions/runs/{run['id']}/attempts/{run['run_attempt']}/jobs"
    )["jobs"]
    files = github_api(f"{pr_api}/files?per_page=100")
    commits = github_api(f"{pr_api}/commits?per_page=100")
    if not eligible(repository, run, pr, jobs, rules, files, commits):
        print(f"Pull request {number} requires manual review.")
        return

    result = github_api(
        f"{pr_api}/merge", "--method", "PUT",
        "-f", "merge_method=squash", "-f", f"sha={run['head_sha']}",
    )
    if not result["merged"]:
        raise SystemExit(result["message"])
    print(f"Merged pull request {number} at {run['head_sha']}.")


if __name__ == "__main__":
    main()
