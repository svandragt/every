import copy
import unittest

from dependabot_merge import eligible, safe_update


class EligibilityTest(unittest.TestCase):
    def setUp(self):
        self.repository = "owner/every"
        self.run = {
            "event": "pull_request",
            "path": ".github/workflows/test.yml",
            "conclusion": "success",
            "head_sha": "tested-head",
        }
        self.pr = {
            "state": "open",
            "draft": False,
            "user": {"login": "dependabot[bot]"},
            "base": {"ref": "main", "repo": {"full_name": self.repository}},
            "head": {"sha": "tested-head", "repo": {"full_name": self.repository}},
            "changed_files": 2,
            "commits": 1,
        }
        self.jobs = [{"name": "test", "conclusion": "success"}]
        self.rules = [{
            "type": "required_status_checks",
            "parameters": {
                "strict_required_status_checks_policy": True,
                "required_status_checks": [{"context": "test", "integration_id": 15368}],
            },
        }]
        self.files = [
            {"filename": name, "status": "modified"}
            for name in ("package.json", "package-lock.json")
        ]
        self.commits = [{
            "sha": "tested-head",
            "author": {"login": "dependabot[bot]"},
            "commit": {"verification": {"verified": True}, "message": ""},
        }]

    def with_updates(self, *kinds):
        entries = "".join(
            f"- dependency-name: package-{index}\n"
            f"  dependency-version: 1.2.3\n"
            f"  update-type: version-update:semver-{kind}\n"
            for index, kind in enumerate(kinds)
        )
        self.commits[0]["commit"]["message"] = (
            f"Bump dependencies\n\n---\nupdated-dependencies:\n{entries}...\n"
        )
        return self.is_eligible()

    def is_eligible(self):
        return eligible(
            self.repository, self.run, self.pr, self.jobs,
            self.rules, self.files, self.commits,
        )

    def test_patch_and_group_with_minor_qualify(self):
        self.assertTrue(self.with_updates("patch"))
        self.assertTrue(self.with_updates("patch", "minor"))
        self.files = [
            {"filename": name, "status": "modified"} for name in ("go.mod", "go.sum")
        ]
        self.assertTrue(self.with_updates("minor"))

    def test_group_with_major_or_missing_metadata_stays_manual(self):
        self.assertFalse(self.with_updates("patch", "major"))
        self.assertFalse(safe_update("Bump packages"))
        self.assertFalse(safe_update(
            "Bump packages\n\n---\nupdated-dependencies:\n- dependency-name: one\n"
            "  update-type: version-update:semver-patch\n- dependency-name: two\n...\n"
        ))

    def test_failed_skipped_or_missing_job_stays_manual(self):
        self.assertTrue(self.with_updates("patch"))
        for jobs in ([], [{"name": "test", "conclusion": "failure"}],
                     [{"name": "test", "conclusion": "skipped"}]):
            with self.subTest(jobs=jobs):
                self.jobs = jobs
                self.assertFalse(self.is_eligible())

    def test_image_workflow_or_rename_stays_manual(self):
        self.assertTrue(self.with_updates("minor"))
        for entry in (
            {"filename": "Dockerfile", "status": "modified"},
            {"filename": ".github/workflows/test.yml", "status": "modified"},
            {"filename": "package.json", "status": "renamed"},
        ):
            with self.subTest(entry=entry):
                self.files[0] = entry
                self.assertFalse(self.is_eligible())

    def test_partial_file_list_stays_manual(self):
        self.assertTrue(self.with_updates("minor"))
        self.files.pop()
        self.assertFalse(self.is_eligible())

    def test_missing_or_non_strict_requirement_stays_manual(self):
        self.assertTrue(self.with_updates("patch"))
        rules = copy.deepcopy(self.rules)
        self.rules = []
        self.assertFalse(self.is_eligible())
        self.rules = rules
        self.rules[0]["parameters"]["strict_required_status_checks_policy"] = False
        self.assertFalse(self.is_eligible())

    def test_stale_run_or_unverified_commit_stays_manual(self):
        self.assertTrue(self.with_updates("patch"))
        self.run["head_sha"] = "old-head"
        self.assertFalse(self.is_eligible())
        self.run["head_sha"] = "tested-head"
        self.commits[0]["commit"]["verification"]["verified"] = False
        self.assertFalse(self.is_eligible())


if __name__ == "__main__":
    unittest.main()
