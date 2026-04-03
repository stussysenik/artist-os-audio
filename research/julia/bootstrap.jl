import Pkg

packages = [
    "DSP",
    "FFTW",
    "Statistics",
    "StatsBase",
    "DataFrames",
    "CSV",
    "Plots",
    "Test",
]

for package in packages
    Pkg.add(package)
end
