from django.urls import path
from . import views

urlpatterns = [
    path('add/', views.create_business, name='create_business'),
]