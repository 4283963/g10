from setuptools import setup, find_packages

setup(
    name="binaryguard-renderer",
    version="0.1.0",
    packages=find_packages(),
    install_requires=[
        "rich>=13.7.0",
        "pyvis>=0.3.2",
        "Jinja2>=3.1.0",
        "networkx>=3.2.0",
    ],
    entry_points={
        "console_scripts": [
            "binaryguard-render=binaryguard_renderer.cli:main",
        ],
    },
    author="BinaryGuard Team",
    description="BinaryGuard report renderer for rich CLI output and HTML visualization",
    python_requires=">=3.9",
)
