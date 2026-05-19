# -*- mode: python ; coding: utf-8 -*-


a = Analysis(
    ['main.py'],
    pathex=[],
    binaries=[],
    datas=[('voice_interface.py', '.'), ('windsurf_monitor.py', '.'), ('llm_bridge.py', '.'), ('memory_store.py', '.'), ('tools.py', '.'), ('coordinator.py', '.')],
    hiddenimports=['tkinter', 'sqlite3', 'uuid', 'json', 'subprocess', 'pathlib', 'threading', 'datetime', 'requests', 'certifi'],
    hookspath=[],
    hooksconfig={},
    runtime_hooks=[],
    excludes=['torch', 'torchvision', 'torchaudio', 'scipy', 'pandas', 'numpy', 'matplotlib', 'sklearn', 'numba', 'llvmlite', 'pyarrow', 'PIL', 'pytest', 'mypy', 'IPython', 'jupyter', 'notebook', 'sqlalchemy', 'OpenSSL'],
    noarchive=False,
    optimize=0,
)
pyz = PYZ(a.pure)

exe = EXE(
    pyz,
    a.scripts,
    [],
    exclude_binaries=True,
    name='MEMBRA Operator',
    debug=False,
    bootloader_ignore_signals=False,
    strip=False,
    upx=True,
    console=False,
    disable_windowed_traceback=False,
    argv_emulation=False,
    target_arch=None,
    codesign_identity=None,
    entitlements_file=None,
)
coll = COLLECT(
    exe,
    a.binaries,
    a.datas,
    strip=False,
    upx=True,
    upx_exclude=[],
    name='MEMBRA Operator',
)
app = BUNDLE(
    coll,
    name='MEMBRA Operator.app',
    icon=None,
    bundle_identifier='ai.membra.operator',
)
