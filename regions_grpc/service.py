import json
from importlib.resources import files

import grpc

from . import regions_pb2, regions_pb2_grpc


_DATA_FILES = {
    regions_pb2.PROVINCE: "province.json",
    regions_pb2.REGENCY: "regency.json",
    regions_pb2.DISTRICT: "district.json",
    regions_pb2.POSTAL_CODE: "postal_code.json",
}

_PARENT_FIELDS = {
    regions_pb2.REGENCY: "province_code",
    regions_pb2.DISTRICT: "regency_code",
}


def _read_data(filename):
    path = files(__package__).joinpath("data", filename)
    return json.loads(path.read_text(encoding="utf-8"))


def _region(level, row):
    code = row.get("postal_code", row.get("code", ""))
    return regions_pb2.Region(
        level=level,
        code=code,
        name=row.get("name", ""),
        province_code=row.get("province_code", ""),
        regency_code=row.get("regency_code", ""),
        district_code=row.get("district_code", ""),
    )


class RegionsService(regions_pb2_grpc.RegionsServiceServicer):
    def __init__(self):
        self._data = {
            level: _read_data(filename) for level, filename in _DATA_FILES.items()
        }

    @staticmethod
    def _level(level, context):
        if level not in _DATA_FILES:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "unsupported region level")
        return level

    def Get(self, request, context):
        level = self._level(request.level, context)
        if not request.code:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "code is required")
        matches = [
            _region(level, row)
            for row in self._data[level]
            if row.get("postal_code", row.get("code")) == request.code
        ]
        if not matches:
            context.abort(grpc.StatusCode.NOT_FOUND, "region not found")
        return regions_pb2.Regions(items=matches)

    def List(self, request, context):
        level = self._level(request.level, context)
        if request.parent_code and level == regions_pb2.PROVINCE:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                "provinces do not have a parent region",
            )
        if request.postal_code and level != regions_pb2.POSTAL_CODE:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                "postal_code filter requires POSTAL_CODE level",
            )

        rows = self._data[level]
        if request.parent_code:
            fields = (
                ("province_code", "regency_code", "district_code")
                if level == regions_pb2.POSTAL_CODE
                else (_PARENT_FIELDS[level],)
            )
            rows = [
                row
                for row in rows
                if any(row.get(field) == request.parent_code for field in fields)
            ]
        if request.postal_code:
            rows = [
                row
                for row in rows
                if row.get("postal_code") == request.postal_code
            ]
        return regions_pb2.Regions(
            items=[_region(level, row) for row in rows]
        )

    def Validate(self, request, context):
        level = self._level(request.level, context)
        if not request.code:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "code is required")
        parent_field = _PARENT_FIELDS.get(level)
        if request.parent_code and level == regions_pb2.PROVINCE:
            context.abort(
                grpc.StatusCode.INVALID_ARGUMENT,
                "provinces do not have a parent region",
            )
        matches = [
            row
            for row in self._data[level]
            if row.get("postal_code", row.get("code")) == request.code
        ]
        if request.parent_code:
            parent_fields = (
                ("province_code", "regency_code", "district_code")
                if level == regions_pb2.POSTAL_CODE
                else (parent_field,)
            )
            matches = [
                row
                for row in matches
                if any(row.get(field) == request.parent_code for field in parent_fields)
            ]
        valid = bool(matches)
        return regions_pb2.Validation(
            valid=valid,
            region=_region(level, matches[0]) if valid else None,
        )
