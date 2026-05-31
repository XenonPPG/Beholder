# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [proto/inner.proto](#proto_inner-proto)
    - [ListServicesResponse](#beholder-ListServicesResponse)
    - [RegisterServiceRequest](#beholder-RegisterServiceRequest)
    - [Service](#beholder-Service)
    - [ServiceRequest](#beholder-ServiceRequest)
  
    - [BeholderInnerService](#beholder-BeholderInnerService)
  
- [proto/outer.proto](#proto_outer-proto)
    - [ServiceSignal](#beholder_handler-ServiceSignal)
  
    - [BeholderOuterService](#beholder_handler-BeholderOuterService)
  
- [Scalar Value Types](#scalar-value-types)



<a name="proto_inner-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## proto/inner.proto



<a name="beholder-ListServicesResponse"></a>

### ListServicesResponse



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| services | [Service](#beholder-Service) | repeated |  |






<a name="beholder-RegisterServiceRequest"></a>

### RegisterServiceRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| overrideStopTimeout | [string](#string) | optional |  |
| overrideDeleteTimeout | [string](#string) | optional |  |






<a name="beholder-Service"></a>

### Service



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| registered_at | [google.protobuf.Timestamp](#google-protobuf-Timestamp) |  |  |
| stop_in | [google.protobuf.Duration](#google-protobuf-Duration) |  |  |
| delete_in | [google.protobuf.Duration](#google-protobuf-Duration) |  |  |






<a name="beholder-ServiceRequest"></a>

### ServiceRequest



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |





 

 

 


<a name="beholder-BeholderInnerService"></a>

### BeholderInnerService


| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| Ping | [.google.protobuf.Empty](#google-protobuf-Empty) | [.google.protobuf.Empty](#google-protobuf-Empty) |  |
| RegisterService | [RegisterServiceRequest](#beholder-RegisterServiceRequest) | [Service](#beholder-Service) |  |
| StopWatching | [ServiceRequest](#beholder-ServiceRequest) | [.google.protobuf.Empty](#google-protobuf-Empty) |  |
| ListServices | [.google.protobuf.Empty](#google-protobuf-Empty) | [ListServicesResponse](#beholder-ListServicesResponse) |  |

 



<a name="proto_outer-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## proto/outer.proto



<a name="beholder_handler-ServiceSignal"></a>

### ServiceSignal



| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  |  |
| signal | [string](#string) |  |  |





 

 

 


<a name="beholder_handler-BeholderOuterService"></a>

### BeholderOuterService


| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| PropagateSignal | [ServiceSignal](#beholder_handler-ServiceSignal) | [.google.protobuf.Empty](#google-protobuf-Empty) |  |

 



## Scalar Value Types

| .proto Type | Notes | C++ | Java | Python | Go | C# | PHP | Ruby |
| ----------- | ----- | --- | ---- | ------ | -- | -- | --- | ---- |
| <a name="double" /> double |  | double | double | float | float64 | double | float | Float |
| <a name="float" /> float |  | float | float | float | float32 | float | float | Float |
| <a name="int32" /> int32 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint32 instead. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="int64" /> int64 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint64 instead. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="uint32" /> uint32 | Uses variable-length encoding. | uint32 | int | int/long | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="uint64" /> uint64 | Uses variable-length encoding. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum or Fixnum (as required) |
| <a name="sint32" /> sint32 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int32s. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sint64" /> sint64 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int64s. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="fixed32" /> fixed32 | Always four bytes. More efficient than uint32 if values are often greater than 2^28. | uint32 | int | int | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="fixed64" /> fixed64 | Always eight bytes. More efficient than uint64 if values are often greater than 2^56. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum |
| <a name="sfixed32" /> sfixed32 | Always four bytes. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sfixed64" /> sfixed64 | Always eight bytes. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="bool" /> bool |  | bool | boolean | boolean | bool | bool | boolean | TrueClass/FalseClass |
| <a name="string" /> string | A string must always contain UTF-8 encoded or 7-bit ASCII text. | string | String | str/unicode | string | string | string | String (UTF-8) |
| <a name="bytes" /> bytes | May contain any arbitrary sequence of bytes. | string | ByteString | str | []byte | ByteString | string | String (ASCII-8BIT) |

