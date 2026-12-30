package errorx

const errDataSetPrefix = "DAT-ERR"

const (
	dataviewerCardNotFound = iota
	datasetBadFormat
	noValidParquetFile
	applicationStatusNotAllowed
	datasetStatusNotAllowed
	datasetAlreadyReferenced
	relatedDatasetAlreadyReferenced
	pendingApplicationExists
)

var (
	// dataviewer card not found
	//
	// Description: The requested dataviewer card could not be located within the system or the specified dataset.
	//
	// en-US: Dataviewer card not found
	ErrDataviewerCardNotFound = CustomError{prefix: errDataSetPrefix, code: dataviewerCardNotFound}
	// dataset has a bad format
	//
	// Description: The uploaded or specified dataset is not in a valid or expected format. Please check the file structure and data types.
	//
	// en-US: Dataset format is invalid
	ErrDatasetBadFormat = CustomError{prefix: errDataSetPrefix, code: datasetBadFormat}
	// no valid parquet file found in the dataset
	//
	// Description: The dataset does not contain any valid Parquet files, which are required for this operation.
	//
	// en-US: No valid Parquet file found
	ErrNoValidParquetFile = CustomError{prefix: errDataSetPrefix, code: noValidParquetFile}
	// application status does not allow the review action
	//
	// Description: The dataset application is not in a pending state and cannot be approved or rejected.
	//
	// en-US: Application status does not allow this operation
	ErrApplicationStatusNotAllowed = CustomError{prefix: errDataSetPrefix, code: applicationStatusNotAllowed}
	// dataset status does not allow the application action
	//
	// Description: The dataset is not in a state that allows the application action to be applied.
	//
	// en-US: Dataset status does not allow this operation
	ErrDatasetStatusNotAllowed = CustomError{prefix: errDataSetPrefix, code: datasetStatusNotAllowed}
	// dataset is already referenced by another dataset
	//
	// Description: The dataset is already referenced by another dataset as a related dataset and cannot be referenced again.
	//
	// en-US: Dataset is already referenced by another dataset
	ErrDatasetAlreadyReferenced = CustomError{prefix: errDataSetPrefix, code: datasetAlreadyReferenced}
	// related dataset is already referenced by another dataset
	//
	// Description: The related dataset is already referenced by another dataset and cannot be used for this application.
	//
	// en-US: Related dataset is already referenced by another dataset
	ErrRelatedDatasetAlreadyReferenced = CustomError{prefix: errDataSetPrefix, code: relatedDatasetAlreadyReferenced}
	// a pending application already exists for this dataset
	//
	// Description: There is already a pending application for this dataset. Only one pending application is allowed per dataset at a time.
	//
	// en-US: A pending application already exists for this dataset
	ErrPendingApplicationExists = CustomError{prefix: errDataSetPrefix, code: pendingApplicationExists}
)

func DataviewerCardNotFound(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(dataviewerCardNotFound),
	}
	return customErr
}

func DatasetBadFormat(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(datasetBadFormat),
	}
	return customErr
}

func NoValidParquetFile(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(noValidParquetFile),
	}
	return customErr
}

func ApplicationStatusNotAllowed(err error, ctx context) error {
	return CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(applicationStatusNotAllowed),
	}
}

func DatasetStatusNotAllowed(err error, ctx context) error {
	return CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(datasetStatusNotAllowed),
	}
}

func DatasetAlreadyReferenced(err error, ctx context) error {
	return CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(datasetAlreadyReferenced),
	}
}

func RelatedDatasetAlreadyReferenced(err error, ctx context) error {
	return CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(relatedDatasetAlreadyReferenced),
	}
}

func PendingApplicationExists(err error, ctx context) error {
	return CustomError{
		prefix:  errDataSetPrefix,
		context: ctx,
		err:     err,
		code:    int(pendingApplicationExists),
	}
}
