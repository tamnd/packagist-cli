package packagist

// Package is one Composer package record from packagist.org.
type Package struct {
	Rank        int    `json:"rank"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Downloads   int64  `json:"downloads"`
	Favers      int    `json:"favers"`
	Repository  string `json:"repository"`
	URL         string `json:"url"`
}

// rawSearchResult is one element in the search response results array.
type rawSearchResult struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Downloads   struct {
		Total int64 `json:"total"`
	} `json:"downloads"`
	URL        string `json:"url"`
	Repository string `json:"repository"`
}

// searchResponse is the top-level search API response.
type searchResponse struct {
	Results []rawSearchResult `json:"results"`
	Total   int               `json:"total"`
}

// rawPackageDetail is the package object inside the packages API response.
type rawPackageDetail struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Repository  string `json:"repository"`
	Downloads   struct {
		Total   int64 `json:"total"`
		Monthly int64 `json:"monthly"`
		Daily   int64 `json:"daily"`
	} `json:"downloads"`
	Favers int `json:"favers"`
}

// packageResponse is the top-level packages API response.
type packageResponse struct {
	Package rawPackageDetail `json:"package"`
}

// ListEntry is one package name from the list endpoint.
type ListEntry struct {
	Rank int    `json:"rank"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// listResponse is the top-level list API response.
type listResponse struct {
	PackageNames []string `json:"packageNames"`
}
