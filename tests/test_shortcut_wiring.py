#!/usr/bin/env python3
"""Guard profile shortcut wiring and default shortcut uniqueness."""

from pathlib import Path
import re
import unittest
import xml.etree.ElementTree as ET


ROOT = Path(__file__).resolve().parents[1]
UI_PATH = ROOT / "src/nekobox/ui/mainwindow.ui"
CPP_PATH = ROOT / "src/gharqad/ui/mainwindow.cpp"
HOTKEY_PATH = ROOT / "src/gharqad/ui/setting/dialog_hotkey.cpp"


class ShortcutWiringTests(unittest.TestCase):
    @staticmethod
    def function_body(source, signature):
        start = source.index(signature)
        brace = source.index("{", start)
        depth = 1
        end = brace + 1
        while depth:
            depth += (source[end] == "{") - (source[end] == "}")
            end += 1
        return source[brace + 1 : end - 1]

    def test_profile_shortcuts_are_unique(self):
        root = ET.parse(UI_PATH).getroot()
        shortcuts = {}
        for action in root.iter("action"):
            shortcut = action.findtext("property[@name='shortcut']/string")
            if not shortcut:
                continue
            name = action.get("name")
            self.assertNotIn(
                shortcut,
                shortcuts,
                f"{shortcut} conflicts between {shortcuts.get(shortcut)} and {name}",
            )
            shortcuts[shortcut] = name

    def test_share_copy_actions_are_configurable_window_shortcuts(self):
        source = CPP_PATH.read_text(encoding="utf-8")
        for action, setting_id in (
            ("menu_copy_links", "m45"),
            ("menu_copy_links_nkr", "m46"),
            ("menu_start", "m47"),
            ("menu_reset_panels", "m48"),
        ):
            self.assertIn(f"ui->{action}->setData(QString(\"{setting_id}\"))", source)

        match = re.search(
            r"void MainWindow::loadShortcuts\(\) \{(.*?)^\}",
            source,
            re.MULTILINE | re.DOTALL,
        )
        self.assertIsNotNone(match)
        load_shortcuts = match.group(1)
        self.assertIn("addAction(action);", load_shortcuts)
        self.assertIn("action->setShortcutContext(Qt::WindowShortcut);", load_shortcuts)
        self.assertIn("Ignoring duplicate shortcut", load_shortcuts)

    def test_new_shortcuts_keep_ui_defaults_without_saved_override(self):
        source = CPP_PATH.read_text(encoding="utf-8")
        match = re.search(
            r"void MainWindow::loadShortcuts\(\) \{(.*?)^\}",
            source,
            re.MULTILINE | re.DOTALL,
        )
        self.assertIsNotNone(match)
        self.assertRegex(match.group(1), r"if \(mp\.count\(data_string\) == 0\) \{\s*continue;")

    def test_hotkey_editor_releases_old_binding_when_reassigned(self):
        source = HOTKEY_PATH.read_text(encoding="utf-8")
        self.assertIn("QKeySequence previous = shortcut;", source)
        self.assertIn("labels.remove(previous);", source)
        self.assertIn("if (key.isEmpty())", source)

    def test_single_profile_updates_avoid_full_table_layout(self):
        source = CPP_PATH.read_text(encoding="utf-8")
        method = self.function_body(
            source,
            "void MainWindow::refresh_proxy_list_impl_refresh_data(",
        )
        self.assertIn("tableModel->notifyProfileChanged(id);", method)
        self.assertRegex(
            method,
            r"notifyProfileChanged\(id\);\s*return;",
        )


if __name__ == "__main__":
    unittest.main(verbosity=2)
