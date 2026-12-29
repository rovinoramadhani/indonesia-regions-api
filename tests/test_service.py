import unittest
from concurrent import futures

import grpc

from regions_grpc import regions_pb2, regions_pb2_grpc
from regions_grpc.service import RegionsService


class RegionsServiceTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = grpc.server(futures.ThreadPoolExecutor(max_workers=2))
        regions_pb2_grpc.add_RegionsServiceServicer_to_server(
            RegionsService(), cls.server
        )
        port = cls.server.add_insecure_port("127.0.0.1:0")
        cls.server.start()
        cls.channel = grpc.insecure_channel(f"127.0.0.1:{port}")
        cls.stub = regions_pb2_grpc.RegionsServiceStub(cls.channel)

    @classmethod
    def tearDownClass(cls):
        cls.channel.close()
        cls.server.stop(None).wait()

    def test_lists_and_gets_provinces(self):
        result = self.stub.List(regions_pb2.ListRequest(level=regions_pb2.PROVINCE))
        self.assertEqual(len(result.items), 38)

        result = self.stub.Get(
            regions_pb2.GetRequest(level=regions_pb2.PROVINCE, code="11")
        )
        self.assertEqual([(item.code, item.name) for item in result.items], [("11", "Aceh")])

    def test_filters_regions_by_parent(self):
        regencies = self.stub.List(
            regions_pb2.ListRequest(
                level=regions_pb2.REGENCY, parent_code="11"
            )
        )
        self.assertTrue(regencies.items)
        self.assertTrue(all(item.province_code == "11" for item in regencies.items))

        districts = self.stub.List(
            regions_pb2.ListRequest(
                level=regions_pb2.DISTRICT, parent_code="11.01"
            )
        )
        self.assertTrue(districts.items)
        self.assertTrue(all(item.regency_code == "11.01" for item in districts.items))

    def test_postal_code_can_map_to_multiple_districts(self):
        result = self.stub.Get(
            regions_pb2.GetRequest(level=regions_pb2.POSTAL_CODE, code="24451")
        )
        self.assertEqual(len(result.items), 2)

        filtered = self.stub.List(
            regions_pb2.ListRequest(
                level=regions_pb2.POSTAL_CODE,
                parent_code="11.03",
                postal_code="24451",
            )
        )
        self.assertEqual(len(filtered.items), 1)
        self.assertEqual(filtered.items[0].district_code, "11.03.08")

    def test_validate_checks_code_and_parent(self):
        valid = self.stub.Validate(
            regions_pb2.ValidateRequest(
                level=regions_pb2.DISTRICT,
                code="11.01.01",
                parent_code="11.01",
            )
        )
        self.assertTrue(valid.valid)
        self.assertEqual(valid.region.name, "Bakongan")

        invalid_parent = self.stub.Validate(
            regions_pb2.ValidateRequest(
                level=regions_pb2.DISTRICT,
                code="11.01.01",
                parent_code="11.02",
            )
        )
        self.assertFalse(invalid_parent.valid)

        invalid_code = self.stub.Validate(
            regions_pb2.ValidateRequest(
                level=regions_pb2.POSTAL_CODE, code="00000"
            )
        )
        self.assertFalse(invalid_code.valid)

    def test_invalid_requests_return_grpc_errors(self):
        with self.assertRaises(grpc.RpcError) as error:
            self.stub.Get(regions_pb2.GetRequest(level=regions_pb2.PROVINCE))
        self.assertEqual(error.exception.code(), grpc.StatusCode.INVALID_ARGUMENT)

        with self.assertRaises(grpc.RpcError) as error:
            self.stub.Get(
                regions_pb2.GetRequest(level=regions_pb2.PROVINCE, code="00")
            )
        self.assertEqual(error.exception.code(), grpc.StatusCode.NOT_FOUND)


if __name__ == "__main__":
    unittest.main()
